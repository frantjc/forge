package dockerd

import (
	"context"
	"io"
	"path/filepath"
	"time"

	"github.com/frantjc/forge"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
	"github.com/moby/term"
	"golang.org/x/sync/errgroup"
)

type Container struct {
	ID string
	*client.Client
}

func (c *Container) GetID() string {
	return c.ID
}

func (c *Container) GoString() string {
	return "&Container{" + c.GetID() + "}"
}

func (c *Container) CopyTo(ctx context.Context, destination string, content io.Reader) error {
	if rc, ok := content.(io.ReadCloser); ok {
		defer rc.Close()
	}

	_, err := c.CopyToContainer(ctx, c.ID, client.CopyToContainerOptions{
		DestinationPath: filepath.Clean(destination),
		Content:         content,
	})
	return err
}

func (c *Container) CopyFrom(ctx context.Context, source string) (io.ReadCloser, error) {
	cfcr, err := c.CopyFromContainer(ctx, c.ID, client.CopyFromContainerOptions{
		SourcePath: filepath.Clean(source),
	})
	return cfcr.Content, err
}

func (c *Container) Start(ctx context.Context) error {
	_, err := c.ContainerStart(ctx, c.ID, client.ContainerStartOptions{})
	return err
}

func (c *Container) Exec(ctx context.Context, containerConfig *forge.ContainerConfig, streams *forge.Streams) (int, error) {
	var (
		stdin          io.Reader
		stdout, stderr io.Writer
		tty            bool
		detachKeys     string
	)
	if streams != nil {
		stdin = streams.In
		stdout = streams.Out
		stderr = streams.Err
		tty = streams.Tty
		if tty {
			stderr = stdout
		}
		detachKeys = streams.DetachKeys
	}

	idr, err := c.ExecCreate(ctx, c.ID, client.ExecCreateOptions{
		User:         containerConfig.User,
		Privileged:   containerConfig.Privileged,
		Env:          containerConfig.Env,
		WorkingDir:   containerConfig.WorkingDir,
		Cmd:          append(containerConfig.Entrypoint, containerConfig.Cmd...),
		TTY:          tty,
		DetachKeys:   detachKeys,
		AttachStdin:  stdin != nil,
		AttachStdout: stdout != nil,
		AttachStderr: stderr != nil,
	})
	if err != nil {
		return -1, err
	}

	hjr, err := c.ExecAttach(ctx, idr.ID, client.ExecAttachOptions{
		TTY: tty,
	})
	if err != nil {
		return -1, err
	}
	defer hjr.Close()

	eg, _ := errgroup.WithContext(ctx)

	eg.Go(func() error {
		if tty {
			if _, err := io.Copy(stdout, hjr.Reader); err != nil {
				return err
			}

			return nil
		}

		if _, err := stdcopy.StdCopy(stdout, stderr, hjr.Reader); err != nil {
			return err
		}

		return nil
	})

	if stdin != nil {
		eg.Go(func() error {
			defer hjr.CloseWrite()

			_stdin := stdin

			if detachKeys != "" {
				detachKeysB, err := term.ToBytes(detachKeys)
				if err != nil {
					return err
				}
				_stdin = term.NewEscapeProxy(_stdin, detachKeysB)
			}

			if _, err := io.Copy(hjr.Conn, _stdin); err != nil {
				return err
			}

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return -1, err
	}

	cei, err := c.ExecInspect(ctx, idr.ID, client.ExecInspectOptions{})
	if err != nil {
		return -1, err
	}

	return cei.ExitCode, nil
}

func (c *Container) Stop(ctx context.Context) error {
	seconds := 0
	if deadline, ok := ctx.Deadline(); ok {
		seconds = int(time.Until(deadline).Seconds())
	}

	_, err := c.ContainerStop(ctx, c.ID, client.ContainerStopOptions{
		Timeout: &seconds,
	})
	return err
}

func (c *Container) Remove(ctx context.Context) error {
	_, err := c.ContainerRemove(ctx, c.ID, client.ContainerRemoveOptions{
		Force: true,
	})
	return err
}
