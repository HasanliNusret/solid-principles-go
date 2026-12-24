package main

import (
	"errors"
	"fmt"
)

type Storage interface {
	Save(key, value string) error
	Load(key string) (string, error)
}

type MemoryStorage struct {
	data map[string]string
}

func (m *MemoryStorage) Save(key, value string) error {
	m.data[key] = value
	return nil
}

func (m *MemoryStorage) Load(key string) (string, error) {
	value, ok := m.data[key]
	if !ok {
		return "", errors.New("not found")
	}
	return value, nil
}

type ArchiveStorage struct {
	data map[string]string
}

func (a *ArchiveStorage) Save(key, value string) error {
	return nil
}

func (a *ArchiveStorage) Load(key string) (string, error) {
	value, ok := a.data[key]
	if !ok {
		return "", errors.New("not found")
	}
	return value, nil
}

func UpdateEmail(s Storage, email string) {
	if err := s.Save("email", email); err != nil {
		fmt.Println("error:", err)
		return
	}

	saved, err := s.Load("email")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("email updated:", saved)
}

func main() {
	memory := &MemoryStorage{data: map[string]string{}}
	archive := &ArchiveStorage{data: map[string]string{"email": "old@example.com"}}

	UpdateEmail(memory, "new@example.com")
	UpdateEmail(archive, "new@example.com")
}