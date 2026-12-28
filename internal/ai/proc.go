package ai

import (
	"bytes"
	"io"
	"os/exec"
	"sync"
	"time"
)

// grace is how long a program has to put its things away when it is told to stop. It may be renewing the person's sign-in just
// then; killed in the middle, it would sign them out.
const grace = 1500 * time.Millisecond

// proc is a program and all it starts.
type proc struct {
	cmd    *exec.Cmd
	done   chan struct{}
	err    error
	mark   string
	once   sync.Once
	stderr tail
	tree   tree
}

// tail keeps the last of what a program said.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if n := len(t.b) - 8192; n > 0 {
		t.b = append([]byte(nil), t.b[n:]...)
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(bytes.ToValidUTF8(t.b, nil))
}

// begin starts a command in a group of its own, without a window.
func begin(command, args, env []string, dir, mark string, stdin io.Reader) (*proc, io.WriteCloser, io.ReadCloser, error) {
	p := &proc{done: make(chan struct{}), mark: mark}
	p.cmd = exec.Command(command[0], append(append([]string{}, command[1:]...), args...)...)
	p.cmd.Dir, p.cmd.Env, p.cmd.Stderr = dir, env, &p.stderr
	// What it leaves running must not keep us waiting for its last words.
	p.cmd.WaitDelay = 2 * time.Second
	var in io.WriteCloser
	var err error
	if stdin != nil {
		p.cmd.Stdin = stdin
	} else if in, err = p.cmd.StdinPipe(); err != nil {
		return nil, nil, nil, err
	}
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, nil, nil, err
	}
	p.tree.prepare(p.cmd)
	if err := p.cmd.Start(); err != nil {
		return nil, nil, nil, err
	}
	p.tree.started(p.cmd)
	return p, in, out, nil
}

// wait is called once, after all of its output was read.
func (p *proc) wait() error {
	p.err = p.cmd.Wait()
	close(p.done)
	// Nothing a job started outlives it.
	p.tree.end(p.cmd.Process.Pid, p.mark)
	return p.err
}

// stop ends the program and everything it started, and returns when they are gone. ask is a kind word tried first.
func (p *proc) stop(ask func()) {
	p.once.Do(func() {
		if ask != nil {
			ask()
		}
		p.tree.ask(p.cmd.Process)
		select {
		case <-p.done:
		case <-time.After(grace):
		}
		p.tree.end(p.cmd.Process.Pid, p.mark)
	})
}
