// Package contacts 提供基于内存 map 的简单通讯录。
package contacts

import (
	"fmt"
	"sort"
)

// Contact 表示一条联系人记录。
type Contact struct {
	Name  string
	Phone string
}

// Book 管理联系人记录；便于按姓名查找。
type Book struct {
	// items 以姓名为键
	items map[string]Contact
}

// New 创建并返回一个已初始化的通讯录。
func New() *Book {
	return &Book{items: map[string]Contact{}}
}

// Add 添加联系人；如果姓名已经存在，则返回错误，不覆盖原记录。
func (b *Book) Add(name, phone string) error {
	if _, ok := b.items[name]; ok {
		return fmt.Errorf("%s 已存在", name)
	}
	b.items[name] = Contact{Name: name, Phone: phone}
	return nil
}

// Get 根据姓名查找联系人；未找到时返回零值和错误。
func (b *Book) Get(name string) (Contact, error) {
	c, ok := b.items[name]
	if !ok {
		return Contact{}, fmt.Errorf("找不到 %s", name)
	}
	return c, nil
}

// Delete 删除指定联系人；姓名不存在时返回错误。
func (b *Book) Delete(name string) error {
	if _, ok := b.items[name]; !ok {
		return fmt.Errorf("找不到 %s", name)
	}
	delete(b.items, name)
	return nil
}

// List 返回所有联系人，并按姓名升序排列。
// map 本身不保证遍历顺序，因此这里先收集到切片再排序。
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

// Update 修改已有联系人的电话号码；如果姓名不存在则返回错误。
func (b *Book) Update(name, phone string) error {
	if _, ok := b.items[name]; !ok {
		return fmt.Errorf("找不到 %s", name)
	}
	b.items[name] = Contact{Name: name, Phone: phone}
	return nil
}
