package bob

import (
	"context"
	crand "crypto/rand"
	"net/http"
	"os"
	"path/filepath"

	lru "github.com/hashicorp/golang-lru/v2"
)

type Status struct {
	Done  bool
	Error error
	Log   string
}

type argschan struct {
	ID   ID
	Path string
	Data string
}

type statuschan struct {
	ID
	status chan Status
}

// Bob is a build manager, not a builder.
type Bob struct {
	newbuild chan argschan
	status   chan statuschan
	ctx      context.Context
	cancel   context.CancelFunc
	builder  *Builder
}

func New(ctx context.Context, builder *Builder) *Bob {
	ctx, cancel := context.WithCancel(ctx)
	b := &Bob{
		newbuild: make(chan argschan, 1),
		status:   make(chan statuschan),
		ctx:      ctx,
		cancel:   cancel,
		builder:  builder,
	}
	go b.bob()
	return b
}

func (bob *Bob) bob() {
	defer bob.cancel()

	synctasks := make(chan func())
	var syncqueue []func()
	m, _ := lru.New[ID, struct {
		error
		string
	}](100)
	go func() {
		for f := range synctasks {
			f()
		}
	}()
	for {
		var taskch chan func()
		var task func()
		if len(syncqueue) > 0 {
			taskch = synctasks
			task = syncqueue[0]
		}
		select {
		case taskch <- task:
			syncqueue = syncqueue[1:]
		case in := <-bob.newbuild:
			syncqueue = append(syncqueue, func() {
				log, err := bob.builder.Build(bob.ctx, in.ID, in.Path, in.Data)
				m.Add(in.ID, struct {
					error
					string
				}{err, string(log)})
			})
		case idstatus := <-bob.status:
			s, ok := m.Get(idstatus.ID)
			idstatus.status <- Status{ok, s.error, s.string}
		case <-bob.ctx.Done():
			return
		}
	}
}

func (bob *Bob) NewBuild(path, data string) ID {
	id := ID(crand.Text())
	bob.newbuild <- argschan{id, path, data}
	return id
}

func (bob *Bob) Status(id ID) Status {
	ch := make(chan Status)
	bob.status <- statuschan{id, ch}
	return <-ch
}

func (bob *Bob) Close() {
	bob.cancel()
}

func (bob *Bob) FileServer(id ID) (http.Handler, error) {
	buildRoot, err := os.OpenRoot(bob.builder.BuildPath)
	if err != nil {
		return nil, err
	}
	public, err := buildRoot.OpenRoot(filepath.Join(string(id), "public"))
	if err != nil {
		return nil, err
	}
	return http.FileServerFS(public.FS()), nil
}
