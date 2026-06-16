package main

import (
	"context"
	"errors"
)

// App struct
type App struct {
	ctx   context.Context
	store *Store
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := NewStore()
	if err != nil {
		panic(err)
	}
	a.store = store
}

func (a *App) shutdown(ctx context.Context) {
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) db() (*Store, error) {
	if a.store == nil {
		return nil, errors.New("store is not initialized")
	}
	return a.store, nil
}

func (a *App) Bootstrap() (*BootstrapData, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.Bootstrap()
}

func (a *App) CreateCategory(input CategoryInput) (*Category, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.CreateCategory(input)
}

func (a *App) DeleteCategory(id int64) error {
	store, err := a.db()
	if err != nil {
		return err
	}
	return store.DeleteCategory(id)
}

func (a *App) CreateTask(input TaskInput) (*Task, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.CreateTask(input)
}

func (a *App) UpdateTask(input Task) (*Task, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.UpdateTask(input)
}

func (a *App) ToggleTask(id int64, done bool) (*Task, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.ToggleTask(id, done)
}

func (a *App) DeleteTask(id int64) error {
	store, err := a.db()
	if err != nil {
		return err
	}
	return store.DeleteTask(id)
}

func (a *App) CreateImportantDate(input ImportantDateInput) (*ImportantDate, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.CreateImportantDate(input)
}

func (a *App) DeleteImportantDate(id int64) error {
	store, err := a.db()
	if err != nil {
		return err
	}
	return store.DeleteImportantDate(id)
}

func (a *App) StartTimer(input TimerInput) (*TimerState, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.StartTimer(input)
}

func (a *App) StopTimer() (*TimeEntry, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.StopTimer()
}

func (a *App) CreateTimeEntry(input TimeEntryInput) (*TimeEntry, error) {
	store, err := a.db()
	if err != nil {
		return nil, err
	}
	return store.CreateTimeEntry(input)
}

func (a *App) DeleteTimeEntry(id int64) error {
	store, err := a.db()
	if err != nil {
		return err
	}
	return store.DeleteTimeEntry(id)
}
