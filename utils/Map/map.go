package Map

import (
	"maps"
	"sync"
)

type Map[Key comparable, Value any] struct {
	mutex sync.RWMutex
	dirty map[Key]Value
}

func New[Key comparable, Value any]() *Map[Key, Value] {
	return &Map[Key, Value]{dirty: make(map[Key]Value)}
}
func NewWithSize[Key comparable, Value any](size int) *Map[Key, Value] {
	return &Map[Key, Value]{dirty: make(map[Key]Value, size)}
}
func NewFromMap[K comparable, V any](source map[K]V) *Map[K, V] {
	var (
		Map = New[K, V]()
	)
	for Key, Value := range source {
		Map.Set(Key, Value)
	}
	return Map
}
func NewFromSlice[K comparable, V any](slice []K, value V) *Map[K, V] {
	var (
		Map = New[K, V]()
	)
	for Index := range slice {
		Map.Set(slice[Index], value)
	}
	return Map
}

func (m *Map[Key, Value]) Map() map[Key]Value {
	return m.dirty
}

func (m *Map[Key, Value]) Set(key Key, value Value) {
	m.mutex.Lock()
	m.dirty[key] = value
	m.mutex.Unlock()
}
func (m *Map[Key, Value]) WithSet(key Key, value Value) *Map[Key, Value] {
	m.Set(key, value)
	return m
}
func (m *Map[Key, Value]) WithValueSet(key Key, value Value) Value {
	m.Set(key, value)
	return value
}

func (m *Map[Key, Value]) Delete(key Key) {
	m.mutex.Lock()
	delete(m.dirty, key)
	m.mutex.Unlock()
}

func (m *Map[Key, Value]) Get(key Key) (Value, bool) {
	m.mutex.RLock()
	value, ok := m.dirty[key]
	m.mutex.RUnlock()
	return value, ok
}
func (m *Map[K, V]) GetValue(key K) V {
	Value, _ := m.Get(key)
	return Value
}

func (m *Map[Key, Value]) Exists(key Key) bool {
	_, ok := m.Get(key)
	return ok
}

func (m *Map[K, V]) Length() int {
	return len(m.dirty)
}

func (m *Map[Key, Value]) Keys() []Key {
	Keys := make([]Key, 0, m.Length())
	m.mutex.RLock()
	for Key := range m.dirty {
		Keys = append(Keys, Key)
	}
	m.mutex.RUnlock()
	return Keys
}
func (m *Map[Key, Value]) EnsureKeys() []Key {
	if m == nil {
		return nil
	}
	return m.Keys()
}

func (m *Map[Key, Value]) Values() []Value {
	Values := make([]Value, 0, m.Length())
	m.mutex.RLock()
	for _, Value := range m.dirty {
		Values = append(Values, Value)
	}
	m.mutex.RUnlock()
	return Values
}
func (m *Map[Key, Value]) EnsureValues() []Value {
	if m == nil {
		return nil
	}
	return m.Values()
}

func (m *Map[K, V]) Range(f func(K, V) bool) {
	m.mutex.RLock()
	for Key, Value := range m.dirty {
		if !f(Key, Value) {
			break
		}
	}
	m.mutex.RUnlock()
}
func (m *Map[Key, Value]) RangeRaw(f func(Key, Value)) {
	m.Range(func(k Key, v Value) bool { f(k, v); return true })
}

func (m *Map[Key, Value]) Copy() *Map[Key, Value] {
	m.mutex.RLock()
	Map := Map[Key, Value]{dirty: maps.Clone(m.dirty)}
	m.mutex.RUnlock()
	return &Map
}

func RecursivelyGet(data interface{}, keys ...interface{}) (_ interface{}, ok bool) {
	var (
		Value = data
	)
	for Index := range keys {
		switch Key := keys[Index].(type) {
		case string:
			Data, ok := data.(map[string]interface{})
			if !ok {
				return nil, false
			}
			Value, ok = Data[Key]
			if !ok {
				return nil, false
			}
			data = Value

		case int:
			Data, ok := data.([]interface{})
			if !ok {
				return nil, false
			}
			if Key < 0 {
				Key = max(0, len(Data)+Key)
			}
			if Key < 0 || Key >= len(Data) {
				continue
			}
			Value = Data[Key]
			data = Value
		}
	}
	return Value, true
}
func RecursivelyGetValue(data interface{}, keys ...interface{}) interface{} {
	Value, _ := RecursivelyGet(data, keys...)
	return Value
}
func RecursivelyGetValueInto[T any](data interface{}, keys ...interface{}) (T, bool) {
	Value, ok := RecursivelyGetValue(data, keys...).(T)
	return Value, ok
}
