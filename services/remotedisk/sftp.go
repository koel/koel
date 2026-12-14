package remotedisk

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/puddle/v2"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"app/config"
)

const (
	connectTimeout = 30 * time.Second
	idleTimeout    = time.Minute

	// connectionLimit stays below the 10 logins at a time that OpenSSH accepts by default.
	connectionLimit = 8
)

// SFTP keeps its connections for a while, as logging in takes longer than most operations. Each connection serves one
// operation at a time, and closing it is how an operation is stopped.
type SFTP struct {
	root        string
	connections *puddle.Pool[*sftpConnection]
}

// SFTPDialer logs in to the server.
type SFTPDialer func(ctx context.Context) (*sftp.Client, io.Closer, error)

type sftpConnection struct {
	files  *sftp.Client
	closer io.Closer
	isLost atomic.Bool
}

func NewSFTP(settings config.SFTP) *SFTP {
	return NewSFTPOver(settings.Root, func(ctx context.Context) (*sftp.Client, io.Closer, error) {
		return logIn(ctx, settings)
	})
}

func NewSFTPOver(root string, dial SFTPDialer) *SFTP {
	connections, err := puddle.NewPool(&puddle.Config[*sftpConnection]{
		MaxSize: connectionLimit,
		Constructor: func(ctx context.Context) (*sftpConnection, error) {
			files, closer, err := dial(ctx)
			if err != nil {
				return nil, err
			}

			connection := &sftpConnection{files: files, closer: closer}
			go func() {
				_ = files.Wait()
				connection.isLost.Store(true)
			}()

			return connection, nil
		},
		Destructor: func(connection *sftpConnection) { _ = connection.closer.Close() },
	})
	if err != nil {
		panic(err)
	}

	return &SFTP{root: strings.TrimRight(root, `/\`), connections: connections}
}

func logIn(ctx context.Context, settings config.SFTP) (*sftp.Client, io.Closer, error) {
	if settings.Host == "" {
		return nil, nil, errors.New("the SFTP server has no address: set SFTP_HOST")
	}

	methods, err := loginMethods(settings)
	if err != nil {
		return nil, nil, err
	}

	address := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	connection, err := (&net.Dialer{Timeout: connectTimeout}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, nil, err
	}

	files, err := openSession(connection, address, &ssh.ClientConfig{
		User:            settings.Username,
		Auth:            methods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		_ = connection.Close()

		return nil, nil, err
	}

	return files, connection, nil
}

func openSession(connection net.Conn, address string, settings *ssh.ClientConfig) (*sftp.Client, error) {
	if err := connection.SetDeadline(time.Now().Add(connectTimeout)); err != nil {
		return nil, err
	}

	session, channels, requests, err := ssh.NewClientConn(connection, address, settings)
	if err != nil {
		return nil, err
	}

	files, err := sftp.NewClient(ssh.NewClient(session, channels, requests), sftp.UseConcurrentWrites(true))
	if err != nil {
		return nil, err
	}

	return files, connection.SetDeadline(time.Time{})
}

func loginMethods(settings config.SFTP) ([]ssh.AuthMethod, error) {
	var methods []ssh.AuthMethod

	if settings.PrivateKey != "" {
		key, err := readPrivateKey(settings.PrivateKey, settings.Passphrase)
		if err != nil {
			return nil, err
		}
		methods = append(methods, ssh.PublicKeys(key))
	}

	if settings.Password != "" {
		methods = append(methods, ssh.Password(settings.Password), ssh.KeyboardInteractive(
			func(_, _ string, questions []string, _ []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range answers {
					answers[i] = settings.Password
				}

				return answers, nil
			},
		))
	}

	return methods, nil
}

// readPrivateKey takes the key itself or the path to it, as SFTP_PRIVATE_KEY may be either.
func readPrivateKey(pathOrKey, passphrase string) (ssh.Signer, error) {
	key := []byte(pathOrKey)
	if !strings.Contains(pathOrKey, "PRIVATE KEY") {
		contents, err := os.ReadFile(pathOrKey)
		if err != nil {
			return nil, errors.New("SFTP_PRIVATE_KEY is neither a private key nor a file Koel can read")
		}
		key = contents
	}

	signer, err := ssh.ParsePrivateKey(key)
	if _, isEncrypted := errors.AsType[*ssh.PassphraseMissingError](err); isEncrypted && passphrase != "" {
		return ssh.ParsePrivateKeyWithPassphrase(key, []byte(passphrase))
	}

	return signer, err
}

func (server *SFTP) Upload(ctx context.Context, localPath, path string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		return server.use(ctx, func(files *sftp.Client) error {
			contents := sizedReader{Reader: movingReader{Reader: file, moved: moved}, size: info.Size()}

			return writeRemoteFile(files, server.fullPath(path), contents)
		})
	})
}

func (server *SFTP) Download(ctx context.Context, path string, destination io.Writer) error {
	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		return server.use(ctx, func(files *sftp.Client) error {
			source, err := files.Open(server.fullPath(path))
			if err != nil {
				return err
			}
			defer source.Close()

			_, err = source.WriteTo(movingWriter{Writer: destination, moved: moved})

			return err
		})
	})
}

func (server *SFTP) Size(ctx context.Context, path string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	var size int64
	err := server.use(ctx, func(files *sftp.Client) error {
		info, err := files.Stat(server.fullPath(path))
		if err == nil {
			size = info.Size()
		}

		return err
	})

	return size, err
}

func (server *SFTP) Copy(ctx context.Context, path, destination string) error {
	return whileMoving(ctx, stallLimit, func(ctx context.Context, moved func()) error {
		return server.use(ctx, func(files *sftp.Client) error {
			source, err := files.Open(server.fullPath(path))
			if err != nil {
				return err
			}
			defer source.Close()

			info, err := source.Stat()
			if err != nil {
				return err
			}

			contents, writer := io.Pipe()
			var reading sync.WaitGroup
			reading.Go(func() {
				_, err := source.WriteTo(movingWriter{Writer: writer, moved: moved})
				_ = writer.CloseWithError(err)
			})
			defer reading.Wait()
			defer contents.Close()

			return writeRemoteFile(files, server.fullPath(destination), sizedReader{Reader: contents, size: info.Size()})
		})
	})
}

// sizedReader gives the size that the client wants before it sends more than one packet at a time.
type sizedReader struct {
	io.Reader
	size int64
}

func (reader sizedReader) Size() int64 {
	return reader.size
}

func (server *SFTP) Delete(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	return server.use(ctx, func(files *sftp.Client) error {
		err := files.Remove(server.fullPath(path))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	})
}

func (server *SFTP) fullPath(name string) string {
	if server.root == "" {
		return name
	}

	return server.root + "/" + strings.TrimLeft(name, "/")
}

// writeRemoteFile leaves nothing behind when it fails.
func writeRemoteFile(files *sftp.Client, name string, contents sizedReader) error {
	file, err := createRemoteFile(files, name)
	if err != nil {
		return err
	}

	_, err = file.ReadFrom(contents)
	if err = errors.Join(err, file.Close()); err != nil {
		_ = files.Remove(name)
	}

	return err
}

func createRemoteFile(files *sftp.Client, name string) (*sftp.File, error) {
	const mode = os.O_WRONLY | os.O_CREATE | os.O_TRUNC

	file, err := files.OpenFile(name, mode)
	if !errors.Is(err, fs.ErrNotExist) {
		return file, err
	}

	if err := files.MkdirAll(path.Dir(name)); err != nil {
		return nil, err
	}

	return files.OpenFile(name, mode)
}

func (server *SFTP) use(ctx context.Context, work func(files *sftp.Client) error) error {
	resource, err := server.connect(ctx)
	if err != nil {
		return err
	}

	connection := resource.Value()
	keepOpen := context.AfterFunc(ctx, func() { _ = connection.closer.Close() })
	err = work(connection.files)

	if !keepOpen() || errors.Is(err, sftp.ErrSSHFxConnectionLost) {
		resource.Destroy()

		return errors.Join(context.Cause(ctx), err)
	}

	resource.Release()
	time.AfterFunc(idleTimeout, server.closeIdleConnections)

	return err
}

// connect passes over connections the server closed meanwhile.
func (server *SFTP) connect(ctx context.Context) (*puddle.Resource[*sftpConnection], error) {
	for {
		resource, err := server.connections.Acquire(ctx)
		if err != nil || !resource.Value().isLost.Load() {
			return resource, err
		}
		resource.Destroy()
	}
}

func (server *SFTP) closeIdleConnections() {
	for _, resource := range server.connections.AcquireAllIdle() {
		if resource.IdleDuration() >= idleTimeout {
			resource.Destroy()
		} else {
			resource.ReleaseUnused()
		}
	}
}
