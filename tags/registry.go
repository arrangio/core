package tags

import "fmt"

// `Registry` maps string tag names to dense 0-based tag ids
type Registry struct {
	byName map[string]int
	names  []string
}

// `NewRegistry` creates an empty `Registry`
func NewRegistry() *Registry {
	return &Registry{
		byName: make(map[string]int),
	}
}

// `Intern` returns the id for `name`, allocating a new id if needed
func (r *Registry) Intern(name string) (int, error) {
	if name == "" {
		return 0, fmt.Errorf("tag name cannot be empty")
	}
	if id, ok := r.byName[name]; ok {
		return id, nil
	}
	if len(r.names) > MaxTagID {
		return 0, fmt.Errorf("tag registry capacity exceeded")
	}
	id := len(r.names)
	r.byName[name] = id
	r.names = append(r.names, name)
	return id, nil
}

// `MustIntern` returns the id for `name` and panics on error
func (r *Registry) MustIntern(name string) int {
	id, err := r.Intern(name)
	if err != nil {
		panic(err)
	}
	return id
}

// `ID` looks up `name` without registering it
func (r *Registry) ID(name string) (int, bool) {
	id, ok := r.byName[name]
	return id, ok
}

// `Name` returns the tag name registered under `id`
func (r *Registry) Name(id int) (string, bool) {
	if id < 0 || id >= len(r.names) {
		return "", false
	}
	return r.names[id], true
}

// `Mask` interns all `names` and returns the combined `Mask`
func (r *Registry) Mask(names ...string) (Mask, error) {
	var m Mask
	for _, name := range names {
		id, err := r.Intern(name)
		if err != nil {
			return Mask{}, err
		}
		m = m.With(id)
	}
	return m, nil
}

// `MustMask` interns all `names`, returns the combined `Mask`, and panics on error
func (r *Registry) MustMask(names ...string) Mask {
	m, err := r.Mask(names...)
	if err != nil {
		panic(err)
	}
	return m
}

// `Len` returns the number of registered tag names
func (r *Registry) Len() int {
	return len(r.names)
}
