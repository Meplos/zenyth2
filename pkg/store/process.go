package store

import (
	"github.com/Meplos/zenyth2/pkg/data"
)

type ProcessStore interface {
	Find(name string) data.Process
	Register(data data.ProcessData)
	List() data.ProcessData
}
