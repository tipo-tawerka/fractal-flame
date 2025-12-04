package nonlinear

import (
	"errors"
	"math/rand"
	"slices"
	"sync"
)

// nonLinear определяет интерфейс для всех нелинейных функций преобразования.
// Каждая функция преобразует координаты точки (x, y) в новые координаты (x', y').
type nonLinear interface {
	// Transform применяет нелинейное преобразование к точке (x, y).
	// Возвращает новые координаты (x', y').
	Transform(x, y float64) (float64, float64)

	// Name возвращает уникальное имя функции преобразования.
	// Используется для идентификации и выбора функции из конфигурации.
	Name() string
}

// mtx защищает доступ к глобальному списку зарегистрированных преобразований.
var (
	mtx           = sync.Mutex{} // Мьютекс для синхронизации доступа
	listNonlinear []nonLinear    // Глобальный реестр всех доступных преобразований
)

// registerNonlinear регистрирует новое нелинейное преобразование в глобальном реестре.
// Вызывается автоматически из init() функций каждого типа преобразования.
// Паникует, если преобразование с таким именем уже зарегистрировано.
func registerNonlinear(nl nonLinear) {
	mtx.Lock()
	defer mtx.Unlock()
	alreadyExist := slices.ContainsFunc(listNonlinear, func(existing nonLinear) bool {
		return existing.Name() == nl.Name()
	})
	if alreadyExist {
		panic("нелинейное преобразование уже зарегистрировано: " + nl.Name())
	}
	listNonlinear = append(listNonlinear, nl)
}

// Transformer управляет набором нелинейных преобразований с их весами.
// При каждом вызове случайным образом выбирает одну функцию на основе весов.
type Transformer struct {
	usage  []nonLinear // Список используемых преобразований
	weight []float64   // Кумулятивные веса для вероятностного выбора
}

// NewTransformer создаёт трансформер со всеми зарегистрированными преобразованиями.
// Использует веса по умолчанию (1.0, 2.0, 3.0, ...).
// Возвращает готовый к использованию Transformer.
func NewTransformer() (*Transformer, error) {
	tr := &Transformer{}
	tr.usage = make([]nonLinear, len(listNonlinear))
	copy(tr.usage, listNonlinear)
	tr.weight = make([]float64, len(listNonlinear))
	for i := range tr.weight {
		tr.weight[i] = 1.0 + float64(i)
	}
	return tr, nil
}

// NewTransformerConf создаёт трансформер с указанными преобразованиями и весами.
// usage - список имён функций для использования (например, ["sinusoidal", "spherical"]).
// weight - веса соответствующих функций (определяют вероятность выбора).
// Возвращает ошибку, если указана несуществующая функция или вес отрицательный.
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
			return nil, errors.New("вес не может быть отрицательным")
		}
		newWeight := prev + w
		tr.weight = append(tr.weight, newWeight)
		prev = newWeight
	}
	return tr, nil
}

// Transform применяет случайно выбранное нелинейное преобразование к точке (x, y).
// Выбор осуществляется на основе весов с использованием генератора случайных чисел.
// rand - генератор случайных чисел для выбора функции.
// x, y - координаты исходной точки.
// Возвращает новые координаты после применения случайно выбранного преобразования.
func (tr *Transformer) Transform(rand *rand.Rand, x, y float64) (float64, float64) {
	r := rand.Float64() * tr.weight[len(tr.weight)-1]
	for i, w := range tr.weight {
		if r <= w {
			return tr.usage[i].Transform(x, y)
		}
	}
	return x, y
}

// addNonLinear добавляет нелинейное преобразование по имени в список используемых.
// Ищет преобразование в глобальном реестре и добавляет его в usage.
// Возвращает ошибку, если преобразование не найдено или уже добавлено.
func (tr *Transformer) addNonLinear(name string) error {
	mtx.Lock()
	defer mtx.Unlock()
	var needleFunc nonLinear
	notInListFunc := slices.ContainsFunc(listNonlinear, func(nl nonLinear) bool {
		if nl.Name() == name {
			needleFunc = nl
			return true
		}
		return false
	})
	if !notInListFunc {
		return errors.New("нелинейное преобразование не найдено: " + name)
	}
	index := slices.IndexFunc(tr.usage, func(nl nonLinear) bool {
		return nl.Name() == name
	})
	if index != -1 {
		return errors.New("нелинейное преобразование уже добавлено: " + name)
	}
	tr.usage = append(tr.usage, needleFunc)
	return nil

}
