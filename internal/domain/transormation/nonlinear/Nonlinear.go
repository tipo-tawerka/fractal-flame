package nonlinear

import (
	"errors"
	"math/rand"
	"sync"
)

type nonLinear interface {
	Transform(x, y float64) (float64, float64)
	Name() string
}

var (
	mtx           = sync.Mutex{}
	listNonlinear []nonLinear
)

func registerNonlinear(nl nonLinear) {
	mtx.Lock()
	defer mtx.Unlock()
	for _, existing := range listNonlinear {
		if existing.Name() == nl.Name() {
			panic("nonlinear transformation already registered: " + nl.Name())
		}
	}
	listNonlinear = append(listNonlinear, nl)
}

type Transformer struct {
	usage  []nonLinear
	weight []float64
}

func NewTransformer() (*Transformer, error) {
	tr := &Transformer{}
	tr.usage = make([]nonLinear, len(listNonlinear))
	copy(tr.usage, listNonlinear)
	tr.weight = make([]float64, len(listNonlinear))
	for i := range tr.weight {
		tr.weight[i] = 1.0
	}
	return tr, nil
}

func NewTransformerConf(usage []string, weight []float64) (*Transformer, error) {
	tr := &Transformer{}
	for _, name := range usage {
		err := tr.addNonLinear(name)
		if err != nil {
			return nil, err
		}
	}

	prev := 0.0
	for _, w := range weight {
		if w < 0 {
			return nil, errors.New("weight must be non-negative")
		}
		newWeight := prev + w
		tr.weight = append(tr.weight, newWeight)
		prev = newWeight
	}
	return tr, nil
}

func (tr *Transformer) Transform(rand *rand.Rand, x, y float64) (float64, float64) {
	r := rand.Float64() * tr.weight[len(tr.weight)-1]
	for i, w := range tr.weight {
		if r <= w {
			return tr.usage[i].Transform(x, y)
		}
	}
	return x, y
}

func (tr *Transformer) addNonLinear(name string) error {
	found := false
	mtx.Lock()
	defer mtx.Unlock()
	for _, nl := range listNonlinear {
		if nl.Name() != name {
			continue
		}
		for _, used := range tr.usage {
			if used.Name() == name {
				return errors.New("nonlinear transformation already used: " + name)
			}
		}
		tr.usage = append(tr.usage, nl)
		found = true
		break
	}
	if !found {
		return errors.New("nonlinear transformation not found: " + name)
	}
	return nil
}
