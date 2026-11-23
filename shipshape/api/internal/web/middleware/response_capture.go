package middleware

import (
	"bufio"
	"io"
	"net"
	"net/http"

	"github.com/felixge/httpsnoop"
)

// responseCapture observes writes without buffering or changing optional writer
// interfaces. Bytes are body bytes accepted by the writer, not wire traffic.
type responseCapture struct {
	status    int
	bytes     int64
	committed bool
	hijacked  bool
}

func (s *responseCapture) commit(status int) {
	if !s.committed {
		s.status = status
		s.committed = true
	}
}

func captureResponse(w http.ResponseWriter) (http.ResponseWriter, *responseCapture) {
	s := &responseCapture{status: http.StatusOK}
	wrapped := httpsnoop.Wrap(w, httpsnoop.Hooks{
		WriteHeader: func(next httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
			return func(status int) {
				if s.committed {
					return
				}
				next(status)
				// 100/102/103 do not commit the final response; 101 switches protocols.
				if status >= 200 || status == http.StatusSwitchingProtocols {
					s.commit(status)
				}
			}
		},
		Write: func(next httpsnoop.WriteFunc) httpsnoop.WriteFunc {
			return func(data []byte) (int, error) {
				if !s.committed {
					w.WriteHeader(http.StatusOK)
					s.commit(http.StatusOK)
				}
				n, err := next(data)
				s.bytes += int64(n)
				return n, err
			}
		},
		ReadFrom: func(next httpsnoop.ReadFromFunc) httpsnoop.ReadFromFunc {
			return func(reader io.Reader) (int64, error) {
				n, err := next(reader)
				if n > 0 {
					s.commit(http.StatusOK)
				}
				s.bytes += n
				return n, err
			}
		},
		Flush: func(next httpsnoop.FlushFunc) httpsnoop.FlushFunc {
			return func() {
				if !s.committed {
					w.WriteHeader(http.StatusOK)
					s.commit(http.StatusOK)
				}
				next()
			}
		},
		Hijack: func(next httpsnoop.HijackFunc) httpsnoop.HijackFunc {
			return func() (net.Conn, *bufio.ReadWriter, error) {
				conn, reader, err := next()
				if err == nil {
					s.hijacked = true
				}
				return conn, reader, err
			}
		},
	})
	return wrapped, s
}
