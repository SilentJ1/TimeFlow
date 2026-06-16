package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db       *sql.DB
	dataPath string
}

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	CreatedAt string `json:"createdAt"`
}

type CategoryInput struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type Task struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Notes         string `json:"notes"`
	CategoryID    int64  `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryColor string `json:"categoryColor"`
	Priority      int    `json:"priority"`
	Status        string `json:"status"`
	DueAt         string `json:"dueAt"`
	ReminderAt    string `json:"reminderAt"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	CompletedAt   string `json:"completedAt"`
}

type TaskInput struct {
	Title      string `json:"title"`
	Notes      string `json:"notes"`
	CategoryID int64  `json:"categoryId"`
	Priority   int    `json:"priority"`
	DueAt      string `json:"dueAt"`
	ReminderAt string `json:"reminderAt"`
}

type ImportantDate struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Date          string `json:"date"`
	Notes         string `json:"notes"`
	RepeatYearly  bool   `json:"repeatYearly"`
	CategoryID    int64  `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryColor string `json:"categoryColor"`
	DaysUntil     int    `json:"daysUntil"`
	CreatedAt     string `json:"createdAt"`
}

type ImportantDateInput struct {
	Title        string `json:"title"`
	Date         string `json:"date"`
	Notes        string `json:"notes"`
	RepeatYearly bool   `json:"repeatYearly"`
	CategoryID   int64  `json:"categoryId"`
}

type TimerState struct {
	CategoryID         int64  `json:"categoryId"`
	CategoryName       string `json:"categoryName"`
	CategoryColor      string `json:"categoryColor"`
	Title              string `json:"title"`
	Notes              string `json:"notes"`
	StartAt            string `json:"startAt"`
	AccumulatedSeconds int64  `json:"accumulatedSeconds"`
	ElapsedSeconds     int64  `json:"elapsedSeconds"`
	Running            bool   `json:"running"`
}

type TimerInput struct {
	CategoryID int64  `json:"categoryId"`
	Title      string `json:"title"`
	Notes      string `json:"notes"`
}

type TimeEntry struct {
	ID              int64  `json:"id"`
	CategoryID      int64  `json:"categoryId"`
	CategoryName    string `json:"categoryName"`
	CategoryColor   string `json:"categoryColor"`
	Title           string `json:"title"`
	Notes           string `json:"notes"`
	StartAt         string `json:"startAt"`
	EndAt           string `json:"endAt"`
	DurationSeconds int64  `json:"durationSeconds"`
	CreatedAt       string `json:"createdAt"`
}

type TimeEntryInput struct {
	CategoryID int64  `json:"categoryId"`
	Title      string `json:"title"`
	Notes      string `json:"notes"`
	StartAt    string `json:"startAt"`
	EndAt      string `json:"endAt"`
}

type CategoryStat struct {
	CategoryID    int64  `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryColor string `json:"categoryColor"`
	Seconds       int64  `json:"seconds"`
}

type DayStat struct {
	Date    string `json:"date"`
	Seconds int64  `json:"seconds"`
}

type Stats struct {
	TodaySeconds int64          `json:"todaySeconds"`
	WeekSeconds  int64          `json:"weekSeconds"`
	MonthSeconds int64          `json:"monthSeconds"`
	OpenTasks    int            `json:"openTasks"`
	DueToday     int            `json:"dueToday"`
	Overdue      int            `json:"overdue"`
	Upcoming     int            `json:"upcoming"`
	ByCategory   []CategoryStat `json:"byCategory"`
	RecentDays   []DayStat      `json:"recentDays"`
}

type BootstrapData struct {
	Categories     []Category      `json:"categories"`
	Tasks          []Task          `json:"tasks"`
	ImportantDates []ImportantDate `json:"importantDates"`
	TimeEntries    []TimeEntry     `json:"timeEntries"`
	Timer          *TimerState     `json:"timer"`
	Stats          *Stats          `json:"stats"`
	DataPath       string          `json:"dataPath"`
}

type scanner interface {
	Scan(dest ...any) error
}

var defaultCategories = []CategoryInput{
	{Name: "学习", Color: "#2563eb"},
	{Name: "工作", Color: "#0f766e"},
	{Name: "生活", Color: "#d97706"},
	{Name: "健康", Color: "#dc2626"},
}

func NewStore() (*Store, error) {
	dir, err := appDataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	dataPath := filepath.Join(dir, "timeflow.db")
	db, err := sql.Open("sqlite", dataPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	store := &Store{db: db, dataPath: dataPath}
	if err := store.configure(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := store.seedDefaults(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func appDataDir() (string, error) {
	if override := strings.TrimSpace(os.Getenv("TIMEFLOW_DATA_DIR")); override != "" {
		return override, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "TimeFlow"), nil
}

func (s *Store) configure() error {
	statements := []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrate() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			color TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			category_id INTEGER NULL REFERENCES categories(id) ON DELETE SET NULL,
			priority INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'todo',
			due_at TEXT NULL,
			reminder_at TEXT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			completed_at TEXT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_status_due ON tasks(status, due_at)`,
		`CREATE TABLE IF NOT EXISTS important_dates (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			date TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			repeat_yearly INTEGER NOT NULL DEFAULT 0,
			category_id INTEGER NULL REFERENCES categories(id) ON DELETE SET NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS time_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
			title TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			start_at TEXT NOT NULL,
			end_at TEXT NOT NULL,
			duration_seconds INTEGER NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_time_entries_start ON time_entries(start_at)`,
		`CREATE TABLE IF NOT EXISTS timer_state (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
			title TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			start_at TEXT NOT NULL,
			accumulated_seconds INTEGER NOT NULL DEFAULT 0,
			running INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL
		)`,
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) seedDefaults() error {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM categories").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, category := range defaultCategories {
		if _, err := s.CreateCategory(category); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Bootstrap() (*BootstrapData, error) {
	categories, err := s.ListCategories()
	if err != nil {
		return nil, err
	}
	tasks, err := s.ListTasks()
	if err != nil {
		return nil, err
	}
	dates, err := s.ListImportantDates()
	if err != nil {
		return nil, err
	}
	entries, err := s.ListTimeEntries(20)
	if err != nil {
		return nil, err
	}
	timer, err := s.GetTimerState()
	if err != nil {
		return nil, err
	}
	stats, err := s.GetStats()
	if err != nil {
		return nil, err
	}
	return &BootstrapData{
		Categories:     categories,
		Tasks:          tasks,
		ImportantDates: dates,
		TimeEntries:    entries,
		Timer:          timer,
		Stats:          stats,
		DataPath:       s.dataPath,
	}, nil
}

func (s *Store) ListCategories() ([]Category, error) {
	rows, err := s.db.Query(`SELECT id, name, color, created_at FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name, &category.Color, &category.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func (s *Store) GetCategory(id int64) (*Category, error) {
	row := s.db.QueryRow(`SELECT id, name, color, created_at FROM categories WHERE id = ?`, id)
	var category Category
	if err := row.Scan(&category.ID, &category.Name, &category.Color, &category.CreatedAt); err != nil {
		return nil, err
	}
	return &category, nil
}

func (s *Store) CreateCategory(input CategoryInput) (*Category, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, errors.New("分类名称不能为空")
	}
	color := strings.TrimSpace(input.Color)
	if color == "" {
		color = "#2563eb"
	}

	result, err := s.db.Exec(
		`INSERT INTO categories (name, color, created_at) VALUES (?, ?, ?)`,
		name,
		color,
		nowString(),
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetCategory(id)
}

func (s *Store) DeleteCategory(id int64) error {
	_, err := s.db.Exec(`DELETE FROM categories WHERE id = ?`, id)
	return err
}

func (s *Store) ListTasks() ([]Task, error) {
	rows, err := s.db.Query(`
		SELECT t.id, t.title, t.notes, t.category_id, COALESCE(c.name, ''), COALESCE(c.color, ''),
			t.priority, t.status, t.due_at, t.reminder_at, t.created_at, t.updated_at, t.completed_at
		FROM tasks t
		LEFT JOIN categories c ON c.id = t.category_id
		ORDER BY CASE t.status WHEN 'todo' THEN 0 ELSE 1 END, COALESCE(t.due_at, '9999'), t.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

func (s *Store) GetTask(id int64) (*Task, error) {
	row := s.db.QueryRow(`
		SELECT t.id, t.title, t.notes, t.category_id, COALESCE(c.name, ''), COALESCE(c.color, ''),
			t.priority, t.status, t.due_at, t.reminder_at, t.created_at, t.updated_at, t.completed_at
		FROM tasks t
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE t.id = ?
	`, id)
	return scanTask(row)
}

func (s *Store) CreateTask(input TaskInput) (*Task, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("计划标题不能为空")
	}
	dueAt, err := optionalDateTime(input.DueAt)
	if err != nil {
		return nil, err
	}
	reminderAt, err := optionalDateTime(input.ReminderAt)
	if err != nil {
		return nil, err
	}
	priority := clampPriority(input.Priority)
	now := nowString()
	result, err := s.db.Exec(`
		INSERT INTO tasks (title, notes, category_id, priority, status, due_at, reminder_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'todo', ?, ?, ?, ?)
	`, title, strings.TrimSpace(input.Notes), optionalInt(input.CategoryID), priority, dueAt, reminderAt, now, now)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetTask(id)
}

func (s *Store) UpdateTask(input Task) (*Task, error) {
	if input.ID == 0 {
		return nil, errors.New("缺少计划 ID")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("计划标题不能为空")
	}
	status := input.Status
	if status != "todo" && status != "done" {
		status = "todo"
	}
	dueAt, err := optionalDateTime(input.DueAt)
	if err != nil {
		return nil, err
	}
	reminderAt, err := optionalDateTime(input.ReminderAt)
	if err != nil {
		return nil, err
	}
	var completedAt any
	if status == "done" {
		if strings.TrimSpace(input.CompletedAt) == "" {
			completedAt = nowString()
		} else {
			completedAt = input.CompletedAt
		}
	}
	_, err = s.db.Exec(`
		UPDATE tasks
		SET title = ?, notes = ?, category_id = ?, priority = ?, status = ?, due_at = ?, reminder_at = ?, updated_at = ?, completed_at = ?
		WHERE id = ?
	`, title, strings.TrimSpace(input.Notes), optionalInt(input.CategoryID), clampPriority(input.Priority), status, dueAt, reminderAt, nowString(), completedAt, input.ID)
	if err != nil {
		return nil, err
	}
	return s.GetTask(input.ID)
}

func (s *Store) ToggleTask(id int64, done bool) (*Task, error) {
	status := "todo"
	var completedAt any
	if done {
		status = "done"
		completedAt = nowString()
	}
	_, err := s.db.Exec(`UPDATE tasks SET status = ?, completed_at = ?, updated_at = ? WHERE id = ?`, status, completedAt, nowString(), id)
	if err != nil {
		return nil, err
	}
	return s.GetTask(id)
}

func (s *Store) DeleteTask(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}

func scanTask(row scanner) (*Task, error) {
	var task Task
	var categoryID sql.NullInt64
	var dueAt, reminderAt, completedAt sql.NullString
	if err := row.Scan(
		&task.ID,
		&task.Title,
		&task.Notes,
		&categoryID,
		&task.CategoryName,
		&task.CategoryColor,
		&task.Priority,
		&task.Status,
		&dueAt,
		&reminderAt,
		&task.CreatedAt,
		&task.UpdatedAt,
		&completedAt,
	); err != nil {
		return nil, err
	}
	if categoryID.Valid {
		task.CategoryID = categoryID.Int64
	}
	task.DueAt = nullableString(dueAt)
	task.ReminderAt = nullableString(reminderAt)
	task.CompletedAt = nullableString(completedAt)
	return &task, nil
}

func (s *Store) ListImportantDates() ([]ImportantDate, error) {
	rows, err := s.db.Query(`
		SELECT d.id, d.title, d.date, d.notes, d.repeat_yearly, d.category_id,
			COALESCE(c.name, ''), COALESCE(c.color, ''), d.created_at
		FROM important_dates d
		LEFT JOIN categories c ON c.id = d.category_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dates := []ImportantDate{}
	for rows.Next() {
		var item ImportantDate
		var repeatYearly int
		var categoryID sql.NullInt64
		if err := rows.Scan(&item.ID, &item.Title, &item.Date, &item.Notes, &repeatYearly, &categoryID, &item.CategoryName, &item.CategoryColor, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.RepeatYearly = repeatYearly == 1
		if categoryID.Valid {
			item.CategoryID = categoryID.Int64
		}
		item.DaysUntil = daysUntil(item.Date, item.RepeatYearly)
		dates = append(dates, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(dates, func(i, j int) bool {
		return dates[i].DaysUntil < dates[j].DaysUntil
	})
	return dates, nil
}

func (s *Store) GetImportantDate(id int64) (*ImportantDate, error) {
	dates, err := s.ListImportantDates()
	if err != nil {
		return nil, err
	}
	for _, item := range dates {
		if item.ID == id {
			return &item, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (s *Store) CreateImportantDate(input ImportantDateInput) (*ImportantDate, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("日期标题不能为空")
	}
	date, err := normalizeDate(input.Date)
	if err != nil {
		return nil, err
	}
	result, err := s.db.Exec(`
		INSERT INTO important_dates (title, date, notes, repeat_yearly, category_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, title, date, strings.TrimSpace(input.Notes), boolInt(input.RepeatYearly), optionalInt(input.CategoryID), nowString())
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetImportantDate(id)
}

func (s *Store) DeleteImportantDate(id int64) error {
	_, err := s.db.Exec(`DELETE FROM important_dates WHERE id = ?`, id)
	return err
}

func (s *Store) GetTimerState() (*TimerState, error) {
	row := s.db.QueryRow(`
		SELECT ts.category_id, c.name, c.color, ts.title, ts.notes, ts.start_at, ts.accumulated_seconds, ts.running
		FROM timer_state ts
		JOIN categories c ON c.id = ts.category_id
		WHERE ts.id = 1
	`)
	var state TimerState
	var running int
	if err := row.Scan(&state.CategoryID, &state.CategoryName, &state.CategoryColor, &state.Title, &state.Notes, &state.StartAt, &state.AccumulatedSeconds, &running); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	state.Running = running == 1
	state.ElapsedSeconds = state.AccumulatedSeconds
	if state.Running {
		start, err := time.Parse(time.RFC3339, state.StartAt)
		if err == nil {
			state.ElapsedSeconds += int64(time.Since(start).Seconds())
		}
	}
	return &state, nil
}

func (s *Store) StartTimer(input TimerInput) (*TimerState, error) {
	if input.CategoryID == 0 {
		return nil, errors.New("请选择计时分类")
	}
	current, err := s.GetTimerState()
	if err != nil {
		return nil, err
	}
	if current != nil {
		return nil, errors.New("已有计时正在进行")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		category, err := s.GetCategory(input.CategoryID)
		if err != nil {
			return nil, err
		}
		title = category.Name
	}
	_, err = s.db.Exec(`
		INSERT INTO timer_state (id, category_id, title, notes, start_at, accumulated_seconds, running, created_at)
		VALUES (1, ?, ?, ?, ?, 0, 1, ?)
	`, input.CategoryID, title, strings.TrimSpace(input.Notes), nowString(), nowString())
	if err != nil {
		return nil, err
	}
	return s.GetTimerState()
}

func (s *Store) StopTimer() (*TimeEntry, error) {
	state, err := s.GetTimerState()
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, errors.New("没有正在进行的计时")
	}
	end := time.Now().UTC()
	duration := state.ElapsedSeconds
	if duration < 1 {
		duration = 1
	}
	result, err := s.db.Exec(`
		INSERT INTO time_entries (category_id, title, notes, start_at, end_at, duration_seconds, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, state.CategoryID, state.Title, state.Notes, state.StartAt, end.Format(time.RFC3339), duration, nowString())
	if err != nil {
		return nil, err
	}
	if _, err := s.db.Exec(`DELETE FROM timer_state WHERE id = 1`); err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetTimeEntry(id)
}

func (s *Store) CreateTimeEntry(input TimeEntryInput) (*TimeEntry, error) {
	if input.CategoryID == 0 {
		return nil, errors.New("请选择记录分类")
	}
	start, err := parseClientTime(input.StartAt)
	if err != nil {
		return nil, err
	}
	end, err := parseClientTime(input.EndAt)
	if err != nil {
		return nil, err
	}
	if !end.After(start) {
		return nil, errors.New("结束时间必须晚于开始时间")
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		category, err := s.GetCategory(input.CategoryID)
		if err != nil {
			return nil, err
		}
		title = category.Name
	}
	result, err := s.db.Exec(`
		INSERT INTO time_entries (category_id, title, notes, start_at, end_at, duration_seconds, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, input.CategoryID, title, strings.TrimSpace(input.Notes), start.Format(time.RFC3339), end.Format(time.RFC3339), int64(end.Sub(start).Seconds()), nowString())
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetTimeEntry(id)
}

func (s *Store) GetTimeEntry(id int64) (*TimeEntry, error) {
	row := s.db.QueryRow(`
		SELECT e.id, e.category_id, c.name, c.color, e.title, e.notes, e.start_at, e.end_at, e.duration_seconds, e.created_at
		FROM time_entries e
		JOIN categories c ON c.id = e.category_id
		WHERE e.id = ?
	`, id)
	return scanTimeEntry(row)
}

func (s *Store) ListTimeEntries(limit int) ([]TimeEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT e.id, e.category_id, c.name, c.color, e.title, e.notes, e.start_at, e.end_at, e.duration_seconds, e.created_at
		FROM time_entries e
		JOIN categories c ON c.id = e.category_id
		ORDER BY e.start_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []TimeEntry{}
	for rows.Next() {
		entry, err := scanTimeEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, *entry)
	}
	return entries, rows.Err()
}

func (s *Store) DeleteTimeEntry(id int64) error {
	_, err := s.db.Exec(`DELETE FROM time_entries WHERE id = ?`, id)
	return err
}

func scanTimeEntry(row scanner) (*TimeEntry, error) {
	var entry TimeEntry
	if err := row.Scan(&entry.ID, &entry.CategoryID, &entry.CategoryName, &entry.CategoryColor, &entry.Title, &entry.Notes, &entry.StartAt, &entry.EndAt, &entry.DurationSeconds, &entry.CreatedAt); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *Store) GetStats() (*Stats, error) {
	now := time.Now()
	todayStart := startOfDay(now)
	weekStart := startOfWeek(now)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

	today, err := s.sumSince(todayStart)
	if err != nil {
		return nil, err
	}
	week, err := s.sumSince(weekStart)
	if err != nil {
		return nil, err
	}
	month, err := s.sumSince(monthStart)
	if err != nil {
		return nil, err
	}
	byCategory, err := s.categoryStatsSince(monthStart)
	if err != nil {
		return nil, err
	}
	recentDays, err := s.recentDayStats(7)
	if err != nil {
		return nil, err
	}
	openTasks, dueToday, overdue, err := s.taskStats(todayStart, todayStart.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	importantDates, err := s.ListImportantDates()
	if err != nil {
		return nil, err
	}
	upcoming := 0
	for _, item := range importantDates {
		if item.DaysUntil >= 0 && item.DaysUntil <= 14 {
			upcoming++
		}
	}

	return &Stats{
		TodaySeconds: today,
		WeekSeconds:  week,
		MonthSeconds: month,
		OpenTasks:    openTasks,
		DueToday:     dueToday,
		Overdue:      overdue,
		Upcoming:     upcoming,
		ByCategory:   byCategory,
		RecentDays:   recentDays,
	}, nil
}

func (s *Store) sumSince(start time.Time) (int64, error) {
	var total sql.NullInt64
	err := s.db.QueryRow(`SELECT SUM(duration_seconds) FROM time_entries WHERE start_at >= ?`, start.UTC().Format(time.RFC3339)).Scan(&total)
	if err != nil {
		return 0, err
	}
	if total.Valid {
		return total.Int64, nil
	}
	return 0, nil
}

func (s *Store) categoryStatsSince(start time.Time) ([]CategoryStat, error) {
	rows, err := s.db.Query(`
		SELECT c.id, c.name, c.color, SUM(e.duration_seconds)
		FROM time_entries e
		JOIN categories c ON c.id = e.category_id
		WHERE e.start_at >= ?
		GROUP BY c.id, c.name, c.color
		ORDER BY SUM(e.duration_seconds) DESC
	`, start.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []CategoryStat{}
	for rows.Next() {
		var item CategoryStat
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.CategoryColor, &item.Seconds); err != nil {
			return nil, err
		}
		stats = append(stats, item)
	}
	return stats, rows.Err()
}

func (s *Store) recentDayStats(days int) ([]DayStat, error) {
	if days < 1 {
		days = 7
	}
	start := startOfDay(time.Now()).AddDate(0, 0, -(days - 1))
	rows, err := s.db.Query(`SELECT start_at, duration_seconds FROM time_entries WHERE start_at >= ?`, start.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := map[string]int64{}
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		totals[date] = 0
	}
	for rows.Next() {
		var startAt string
		var seconds int64
		if err := rows.Scan(&startAt, &seconds); err != nil {
			return nil, err
		}
		parsed, err := time.Parse(time.RFC3339, startAt)
		if err != nil {
			continue
		}
		date := parsed.In(time.Local).Format("2006-01-02")
		if _, ok := totals[date]; ok {
			totals[date] += seconds
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]DayStat, 0, days)
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		result = append(result, DayStat{Date: date, Seconds: totals[date]})
	}
	return result, nil
}

func (s *Store) taskStats(dayStart, dayEnd time.Time) (int, int, int, error) {
	var openTasks, dueToday, overdue int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'todo'`).Scan(&openTasks); err != nil {
		return 0, 0, 0, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'todo' AND due_at >= ? AND due_at < ?`, dayStart.UTC().Format(time.RFC3339), dayEnd.UTC().Format(time.RFC3339)).Scan(&dueToday); err != nil {
		return 0, 0, 0, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'todo' AND due_at IS NOT NULL AND due_at < ?`, dayStart.UTC().Format(time.RFC3339)).Scan(&overdue); err != nil {
		return 0, 0, 0, err
	}
	return openTasks, dueToday, overdue, nil
}

func optionalInt(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}

func optionalDateTime(value string) (any, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := parseClientTime(value)
	if err != nil {
		return nil, err
	}
	return parsed.Format(time.RFC3339), nil
}

func parseClientTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("时间不能为空")
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), nil
	}
	layouts := []string{
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间: %s", value)
}

func normalizeDate(value string) (string, error) {
	parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(value), time.Local)
	if err != nil {
		return "", errors.New("日期格式应为 YYYY-MM-DD")
	}
	return parsed.Format("2006-01-02"), nil
}

func nullableString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func clampPriority(value int) int {
	if value < 0 {
		return 0
	}
	if value > 3 {
		return 3
	}
	return value
}

func daysUntil(dateValue string, repeatYearly bool) int {
	date, err := time.ParseInLocation("2006-01-02", dateValue, time.Local)
	if err != nil {
		return 0
	}
	today := startOfDay(time.Now())
	target := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	if repeatYearly {
		target = time.Date(today.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
		if target.Before(today) {
			target = target.AddDate(1, 0, 0)
		}
	}
	return int(target.Sub(today).Hours() / 24)
}

func startOfDay(value time.Time) time.Time {
	local := value.In(time.Local)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.Local)
}

func startOfWeek(value time.Time) time.Time {
	day := int(value.In(time.Local).Weekday())
	if day == 0 {
		day = 7
	}
	return startOfDay(value).AddDate(0, 0, 1-day)
}

func nowString() string {
	return time.Now().UTC().Format(time.RFC3339)
}
