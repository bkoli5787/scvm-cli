package ui

import (
	"fmt"
	"time"
)

type Spinner struct {
	stop    chan bool
	message string
}

func NewSpinner(msg string) *Spinner {
	return &Spinner{
		stop:    make(chan bool),
		message: msg,
	}
}

func (s *Spinner) Start() {
	go func() {
		chars := []string{"|", "/", "-", "\\"}
		i := 0
		for {
			select {
			case <-s.stop:
				return
			default:
				fmt.Printf("\r%s %s ", s.message, chars[i])
				i = (i + 1) % len(chars)
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()
}

func (s *Spinner) Stop() {
	s.stop <- true
	fmt.Printf("\r%s... Done!   \n", s.message)
}