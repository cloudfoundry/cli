// Package sshtest provides fixtures shared by the CLI's SSH test suites.
package sshtest

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"

	"golang.org/x/crypto/ssh"
)

type Reader struct {
	ReadStub func([]byte) (int, error)
	reads    atomic.Int32
}

func (r *Reader) Read(p []byte) (int, error) {
	r.reads.Add(1)
	if r.ReadStub != nil {
		return r.ReadStub(p)
	}
	return 0, io.EOF
}

func (r *Reader) ReadCallCount() int { return int(r.reads.Load()) }

type Writer struct {
	WriteStub func([]byte) (int, error)
	writes    atomic.Int32
}

func (w *Writer) Write(p []byte) (int, error) {
	w.writes.Add(1)
	if w.WriteStub != nil {
		return w.WriteStub(p)
	}
	return len(p), nil
}

func (w *Writer) WriteCallCount() int { return int(w.writes.Load()) }

type ReadCloser struct{ Reader }

func (*ReadCloser) Close() error { return nil }

type WriteCloser struct {
	Writer
	closes atomic.Int32
}

func (w *WriteCloser) Close() error {
	w.closes.Add(1)
	return nil
}

func (w *WriteCloser) CloseCallCount() int { return int(w.closes.Load()) }

// SSHConn only implements the SSH request operation used by the CLI's keepalive.
type SSHConn struct {
	ssh.Conn
	SendRequestStub func(string, bool, []byte) (bool, []byte, error)
}

func (c *SSHConn) SendRequest(name string, wantReply bool, payload []byte) (bool, []byte, error) {
	if c.SendRequestStub != nil {
		return c.SendRequestStub(name, wantReply, payload)
	}
	return true, nil, nil
}

type Listener struct {
	AcceptStub func() (net.Conn, error)
	CloseStub  func() error
	accepts    atomic.Int32
	closes     atomic.Int32
}

func (l *Listener) Accept() (net.Conn, error) {
	l.accepts.Add(1)
	if l.AcceptStub != nil {
		return l.AcceptStub()
	}
	return nil, net.ErrClosed
}

func (l *Listener) Close() error {
	l.closes.Add(1)
	if l.CloseStub != nil {
		return l.CloseStub()
	}
	return nil
}

func (*Listener) Addr() net.Addr { return &net.TCPAddr{} }

func (l *Listener) AcceptCallCount() int { return int(l.accepts.Load()) }
func (l *Listener) CloseCallCount() int  { return int(l.closes.Load()) }

// Conn tracks whether a connection returned alongside a dial error is closed.
type Conn struct {
	net.Conn
	closes atomic.Int32
}

func (c *Conn) Close() error {
	c.closes.Add(1)
	return nil
}

func (c *Conn) CloseCallCount() int { return int(c.closes.Load()) }

type AcceptError struct{ Retry bool }

func (AcceptError) Error() string     { return "accept failed" }
func (AcceptError) Timeout() bool     { return false }
func (e AcceptError) Temporary() bool { return e.Retry }

type EchoServer struct {
	Addr    string
	accepts atomic.Int32
}

func (s *EchoServer) AcceptCount() int { return int(s.accepts.Load()) }

// StartEchoServer listens on loopback and closes all connections at test cleanup.
func StartEchoServer(t interface{ Cleanup(func()) }) (*EchoServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	server := &EchoServer{Addr: listener.Addr().String()}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	t.Cleanup(func() {
		_ = listener.Close()
		cancel()
		<-done
	})
	go func() {
		defer close(done)
		var connections sync.WaitGroup
		defer connections.Wait()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			server.accepts.Add(1)
			connections.Go(func() {
				defer conn.Close()
				stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
				defer stop()
				_, _ = io.Copy(conn, conn)
			})
		}
	}()
	return server, nil
}
