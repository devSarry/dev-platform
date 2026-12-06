package notify

import (
	"context"
	"sync"
)

// Sent is one recorded send.
type Sent struct {
	Target  Target
	Message Message
}

// Fake records notifications in tests.
type Fake struct {
	Err error

	mutex sync.Mutex
	sent  []Sent
}

func NewFake() *Fake {
	return &Fake{}
}

func (f *Fake) Send(ctx context.Context, target Target, message Message) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.Err != nil {
		return f.Err
	}

	f.sent = append(f.sent, Sent{Target: target, Message: message})

	return nil
}

func (f *Fake) Sent() []Sent {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return append([]Sent(nil), f.sent...)
}
