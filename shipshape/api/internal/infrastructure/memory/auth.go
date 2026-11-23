// Package memory provides a development-only, single-process auth store.
package memory

import (
	"context"
	"sync"
	"time"

	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
)

type Store struct {
	mu       sync.Mutex
	otps     map[string]model.OTPState
	sessions map[[32]byte]model.Session
	byEmail  map[string][32]byte
}

func New() *Store {
	return &Store{otps: make(map[string]model.OTPState), sessions: make(map[[32]byte]model.Session), byEmail: make(map[string][32]byte)}
}

func (s *Store) UpdateOTP(ctx context.Context, email string, update func(*model.OTPState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	state := s.otps[email]
	state.Requests = append([]time.Time(nil), state.Requests...)
	update(&state)
	state.Requests = append([]time.Time(nil), state.Requests...)
	s.otps[email] = state
	return nil
}

func (s *Store) ReplaceSession(ctx context.Context, session model.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if old, ok := s.byEmail[session.Email]; ok {
		delete(s.sessions, old)
	}
	s.sessions[session.Digest] = session
	s.byEmail[session.Email] = session.Digest
	return nil
}

func (s *Store) FindSession(ctx context.Context, digest [32]byte) (*model.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	session, ok := s.sessions[digest]
	if !ok {
		return nil, nil
	}
	return &session, nil
}

func (s *Store) DeleteSession(ctx context.Context, digest [32]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if session, ok := s.sessions[digest]; ok {
		delete(s.sessions, digest)
		if s.byEmail[session.Email] == digest {
			delete(s.byEmail, session.Email)
		}
	}
	return nil
}

var _ iface.AuthStore = (*Store)(nil)
