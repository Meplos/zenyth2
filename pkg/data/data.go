package data

import (
	"time"

	"github.com/google/uuid"
)

type ProcessState string

const (
	PROCESS_RUNNING ProcessState = "RUNNING"
	PROCESS_IDLE    ProcessState = "IDLE"
	PROCESS_STOPPED ProcessState = "STOPPED"
	PROCESS_ERR     ProcessState = "ERRORED"
)

type Process interface {
	Execute(params any)
}

type ProcessData interface {
	ID() uuid.UUID
	Name() string
	Params() any
	LastExec() time.Time
	State() ProcessState
}
