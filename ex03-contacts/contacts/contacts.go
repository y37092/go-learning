package contacts

import (
	"fmt"
	"sort"
)

type Contact struct {
	Name  string
	Phone string
}

type Book struct {
	items map[string]Contact
}

func New() *Book {
	return &Book{items: map[string]Contact{}}
}

func (b *Book) Add(name, phone string) error {
	if _, ok := b.items[name]; ok {
		return fmt.Errorf("%s 已存在", name)
	}
	b.items[name] = Contact{Name: name, Phone: phone}
	return nil
}

func (b *Book) Get(name string) (Contact, error) {
	c, ok := b.items[name]
	if !ok {
		return Contact{}, fmt.Errorf("找不到 %s", name)
	}
	return c, nil
}

func (b *Book) Delete(name string) error {
	if _, ok := b.items[name]; !ok {
		return fmt.Errorf("找不到 %s", name)
	}
	delete(b.items, name)
	return nil
}

func (b *Book) List() []Contact {
	list := make([]Contact, 0, len(b.items))
	for _, c := range b.items {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list
}

func (b *Book) Update(name, phone string) error {
	if _, ok := b.items[name]; !ok {
		return fmt.Errorf("找不到 %s", name)
	}
	b.items[name] = Contact{Name: name, Phone: phone}
	return nil
}
