package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

/*
学生/教师选课系统
生产级示例：完整的选课系统

功能：
1. 学生注册/登录（密码加密）
2. 教师管理课程（时间、教室管理）
3. 学生选课/退课（时间冲突检查）
4. 课程查询
5. 成绩管理
6. 前端页面

数据库表：
- users (用户表)
- courses (课程表，包含时间、教室信息)
- enrollments (选课表)

限制条件：
1. 老师不能在同一时间出现在不同教室上同一门课程
2. 学生不能选择时间冲突的课程
3. 课程容量限制
4. 密码加密存储
*/

// User 用户模型
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	Role     string `json:"role"` // student, teacher
	Name     string `json:"name"`
}

// Course 课程模型
type Course struct {
	ID          int    `json:"id"`
	TeacherID   int    `json:"teacher_id"`
	TeacherName string `json:"teacher_name"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
	Enrolled    int    `json:"enrolled"`
	Status      string `json:"status"` // open, closed
	// 新增字段：时间、教室信息
	DayOfWeek   int    `json:"day_of_week"`   // 1-7 (Monday-Sunday)
	StartTime   string `json:"start_time"`     // HH:MM format
	EndTime     string `json:"end_time"`       // HH:MM format
	Classroom   string `json:"classroom"`      // 教室名称
}

// Enrollment 选课模型
type Enrollment struct {
	ID         int      `json:"id"`
	StudentID  int      `json:"student_id"`
	CourseID   int      `json:"course_id"`
	Status     string   `json:"status"` // enrolled, dropped
	Grade      *float64 `json:"grade"`
	CourseName string   `json:"course_name"`
	CreatedAt  string   `json:"created_at"`
}

// Service 服务层
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	// 配置数据库连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &Service{db: db}
}

// HashPassword 使用 bcrypt 加密密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ValidateInput 输入验证
func ValidateInput(username, password string) error {
	if strings.TrimSpace(username) == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if len(username) < 3 || len(username) > 50 {
		return fmt.Errorf("用户名长度必须在3-50个字符之间")
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("密码不能为空")
	}
	if len(password) < 6 {
		return fmt.Errorf("密码长度至少6个字符")
	}
	return nil
}

// GetUserByUsername 获取用户
func (s *Service) GetUserByUsername(username string) (*User, error) {
	if strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("用户名不能为空")
	}
	
	user := &User{}
	err := s.db.QueryRow("SELECT id, username, password, role, name FROM users WHERE username=?", username).
		Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Name)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("用户不存在")
	}
	return user, err
}

// RegisterUser 注册用户
func (s *Service) RegisterUser(username, password, role, name string) (*User, error) {
	// 输入验证
	if err := ValidateInput(username, password); err != nil {
		return nil, err
	}
	if role != "student" && role != "teacher" {
		return nil, fmt.Errorf("角色必须是student或teacher")
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("姓名不能为空")
	}

	// 检查用户名是否已存在
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username=?", username).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("检查用户名失败: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 插入用户
	query := `INSERT INTO users (username, password, role, name) VALUES (?, ?, ?, ?)`
	result, err := s.db.Exec(query, username, hashedPassword, role, name)
	if err != nil {
		return nil, fmt.Errorf("注册失败: %w", err)
	}

	id, _ := result.LastInsertId()
	return &User{
		ID:       int(id),
		Username: username,
		Role:     role,
		Name:     name,
	}, nil
}

// ListCourses 列出课程
func (s *Service) ListCourses(role string, userID int) ([]Course, error) {
	var query string
	var rows *sql.Rows
	var err error

	if role == "teacher" {
		query = `SELECT c.id, c.teacher_id, u.name, c.name, c.description, c.capacity, 
			(SELECT COUNT(*) FROM enrollments WHERE course_id=c.id AND status='enrolled') as enrolled,
			c.status, c.day_of_week, c.start_time, c.end_time, c.classroom
			FROM courses c 
			JOIN users u ON c.teacher_id = u.id 
			WHERE c.teacher_id = ?`
		rows, err = s.db.Query(query, userID)
	} else {
		query = `SELECT c.id, c.teacher_id, u.name, c.name, c.description, c.capacity,
			(SELECT COUNT(*) FROM enrollments WHERE course_id=c.id AND status='enrolled') as enrolled,
			c.status, c.day_of_week, c.start_time, c.end_time, c.classroom
			FROM courses c 
			JOIN users u ON c.teacher_id = u.id 
			WHERE c.status = 'open'`
		rows, err = s.db.Query(query)
	}

	if err != nil {
		return nil, fmt.Errorf("查询课程失败: %w", err)
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.TeacherID, &c.TeacherName, &c.Name, &c.Description, 
			&c.Capacity, &c.Enrolled, &c.Status, &c.DayOfWeek, &c.StartTime, &c.EndTime, &c.Classroom)
		if err != nil {
			return nil, fmt.Errorf("扫描课程数据失败: %w", err)
		}
		courses = append(courses, c)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历课程数据失败: %w", err)
	}
	
	return courses, nil
}

// checkTimeConflict 检查时间冲突
func (s *Service) checkTimeConflict(dayOfWeek int, startTime, endTime string, excludeCourseID int) (bool, error) {
	query := `SELECT COUNT(*) FROM courses 
		WHERE day_of_week = ? 
		AND status = 'open'
		AND id != ?
		AND (
			(start_time <= ? AND end_time > ?) OR
			(start_time < ? AND end_time >= ?) OR
			(start_time >= ? AND end_time <= ?)
		)`
	
	var count int
	err := s.db.QueryRow(query, dayOfWeek, excludeCourseID, startTime, startTime, endTime, endTime, startTime, endTime).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// checkTeacherTimeConflict 检查老师时间冲突
func (s *Service) checkTeacherTimeConflict(teacherID int, dayOfWeek int, startTime, endTime string, excludeCourseID int) (bool, error) {
	query := `SELECT COUNT(*) FROM courses 
		WHERE teacher_id = ?
		AND day_of_week = ? 
		AND status = 'open'
		AND id != ?
		AND (
			(start_time <= ? AND end_time > ?) OR
			(start_time < ? AND end_time >= ?) OR
			(start_time >= ? AND end_time <= ?)
		)`
	
	var count int
	err := s.db.QueryRow(query, teacherID, dayOfWeek, excludeCourseID, startTime, startTime, endTime, endTime, startTime, endTime).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// checkStudentTimeConflict 检查学生时间冲突
func (s *Service) checkStudentTimeConflict(studentID int, dayOfWeek int, startTime, endTime string, excludeCourseID int) (bool, error) {
	query := `SELECT COUNT(*) FROM enrollments e
		JOIN courses c ON e.course_id = c.id
		WHERE e.student_id = ?
		AND e.status = 'enrolled'
		AND c.day_of_week = ?
		AND c.id != ?
		AND (
			(c.start_time <= ? AND c.end_time > ?) OR
			(c.start_time < ? AND c.end_time >= ?) OR
			(c.start_time >= ? AND c.end_time <= ?)
		)`
	
	var count int
	err := s.db.QueryRow(query, studentID, dayOfWeek, excludeCourseID, startTime, startTime, endTime, endTime, startTime, endTime).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// EnrollCourse 选课（使用事务）
func (s *Service) EnrollCourse(studentID, courseID int) error {
	// 输入验证
	if studentID <= 0 {
		return fmt.Errorf("学生ID无效")
	}
	if courseID <= 0 {
		return fmt.Errorf("课程ID无效")
	}

	// 开始事务
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	// 检查是否已选过此课程
	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM enrollments WHERE student_id=? AND course_id=? AND status='enrolled'",
		studentID, courseID).Scan(&count)
	if err != nil {
		return fmt.Errorf("查询选课记录失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("已经选过此课程")
	}

	// 获取课程信息
	var capacity, enrolled int
	var dayOfWeek int
	var startTime, endTime string
	err = tx.QueryRow(`SELECT capacity, day_of_week, start_time, end_time,
		(SELECT COUNT(*) FROM enrollments WHERE course_id=? AND status='enrolled') as enrolled
		FROM courses WHERE id=?`, courseID, courseID).
		Scan(&capacity, &dayOfWeek, &startTime, &endTime, &enrolled)
	if err == sql.ErrNoRows {
		return fmt.Errorf("课程不存在")
	}
	if err != nil {
		return fmt.Errorf("查询课程信息失败: %w", err)
	}

	// 检查课程容量
	if enrolled >= capacity {
		return fmt.Errorf("课程已满")
	}

	// 检查学生时间冲突
	hasConflict, err := s.checkStudentTimeConflict(studentID, dayOfWeek, startTime, endTime, courseID)
	if err != nil {
		return fmt.Errorf("检查时间冲突失败: %w", err)
	}
	if hasConflict {
		return fmt.Errorf("该时间段已有其他课程，时间冲突")
	}

	// 插入选课记录
	query := `INSERT INTO enrollments (student_id, course_id, status) VALUES (?, ?, 'enrolled')`
	_, err = tx.Exec(query, studentID, courseID)
	if err != nil {
		return fmt.Errorf("选课失败: %w", err)
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// DropCourse 退课（使用事务）
func (s *Service) DropCourse(studentID, courseID int) error {
	// 输入验证
	if studentID <= 0 {
		return fmt.Errorf("学生ID无效")
	}
	if courseID <= 0 {
		return fmt.Errorf("课程ID无效")
	}

	// 开始事务
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	query := `UPDATE enrollments SET status='dropped' WHERE student_id=? AND course_id=? AND status='enrolled'`
	result, err := tx.Exec(query, studentID, courseID)
	if err != nil {
		return fmt.Errorf("退课失败: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("未找到选课记录")
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// GetStudentCourses 获取学生选课列表
func (s *Service) GetStudentCourses(studentID int) ([]Enrollment, error) {
	if studentID <= 0 {
		return nil, fmt.Errorf("学生ID无效")
	}

	query := `SELECT e.id, e.student_id, e.course_id, e.status, e.grade, e.created_at,
		c.name as course_name FROM enrollments e
		JOIN courses c ON e.course_id = c.id
		WHERE e.student_id = ? AND e.status = 'enrolled'
		ORDER BY e.created_at DESC`
	rows, err := s.db.Query(query, studentID)
	if err != nil {
		return nil, fmt.Errorf("查询选课列表失败: %w", err)
	}
	defer rows.Close()

	var enrollments []Enrollment
	for rows.Next() {
		var e Enrollment
		err := rows.Scan(&e.ID, &e.StudentID, &e.CourseID, &e.Status, &e.Grade, &e.CreatedAt, &e.CourseName)
		if err != nil {
			return nil, fmt.Errorf("扫描选课数据失败: %w", err)
		}
		enrollments = append(enrollments, e)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历选课数据失败: %w", err)
	}
	
	return enrollments, nil
}

// CreateCourse 创建课程（检查老师时间冲突）
func (s *Service) CreateCourse(course *Course) error {
	// 输入验证
	if course.TeacherID <= 0 {
		return fmt.Errorf("教师ID无效")
	}
	if strings.TrimSpace(course.Name) == "" {
		return fmt.Errorf("课程名称不能为空")
	}
	if course.Capacity <= 0 {
		return fmt.Errorf("课程容量必须大于0")
	}
	if course.DayOfWeek < 1 || course.DayOfWeek > 7 {
		return fmt.Errorf("星期数必须在1-7之间")
	}
	if strings.TrimSpace(course.StartTime) == "" || strings.TrimSpace(course.EndTime) == "" {
		return fmt.Errorf("课程时间不能为空")
	}
	if strings.TrimSpace(course.Classroom) == "" {
		return fmt.Errorf("教室不能为空")
	}

	// 检查老师时间冲突
	hasConflict, err := s.checkTeacherTimeConflict(course.TeacherID, course.DayOfWeek, course.StartTime, course.EndTime, 0)
	if err != nil {
		return fmt.Errorf("检查时间冲突失败: %w", err)
	}
	if hasConflict {
		return fmt.Errorf("该时间段老师已有其他课程，时间冲突")
	}

	// 开始事务
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	query := `INSERT INTO courses (teacher_id, name, description, capacity, day_of_week, start_time, end_time, classroom) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := tx.Exec(query, course.TeacherID, course.Name, course.Description, course.Capacity,
		course.DayOfWeek, course.StartTime, course.EndTime, course.Classroom)
	if err != nil {
		return fmt.Errorf("创建课程失败: %w", err)
	}
	
	id, _ := result.LastInsertId()
	course.ID = int(id)

	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// 初始化数据库
func initDatabase(db *sql.DB) error {
	sqls := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL,
			role ENUM('student', 'teacher') NOT NULL,
			name VARCHAR(100) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_username (username)
		)`,
		`CREATE TABLE IF NOT EXISTS courses (
			id INT AUTO_INCREMENT PRIMARY KEY,
			teacher_id INT NOT NULL,
			name VARCHAR(200) NOT NULL,
			description TEXT,
			capacity INT NOT NULL DEFAULT 30,
			status ENUM('open', 'closed') DEFAULT 'open',
			day_of_week INT NOT NULL COMMENT '1-7 (Monday-Sunday)',
			start_time TIME NOT NULL,
			end_time TIME NOT NULL,
			classroom VARCHAR(100) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (teacher_id) REFERENCES users(id),
			INDEX idx_teacher_time (teacher_id, day_of_week, start_time, end_time),
			INDEX idx_status (status)
		)`,
		`CREATE TABLE IF NOT EXISTS enrollments (
			id INT AUTO_INCREMENT PRIMARY KEY,
			student_id INT NOT NULL,
			course_id INT NOT NULL,
			status ENUM('enrolled', 'dropped') DEFAULT 'enrolled',
			grade DECIMAL(5,2),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY unique_enrollment (student_id, course_id, status),
			FOREIGN KEY (student_id) REFERENCES users(id),
			FOREIGN KEY (course_id) REFERENCES courses(id),
			INDEX idx_student (student_id),
			INDEX idx_course (course_id)
		)`,
	}

	for _, sql := range sqls {
		if _, err := db.Exec(sql); err != nil {
			return fmt.Errorf("创建表失败: %w", err)
		}
	}

	// 插入测试数据（密码已加密）
	testUsers := []struct {
		username string
		password string
		role     string
		name     string
	}{
		{"student1", "123456", "student", "学生1"},
		{"teacher1", "123456", "teacher", "教师1"},
		{"teacher2", "123456", "teacher", "教师2"},
	}

	for _, u := range testUsers {
		hashedPassword, _ := HashPassword(u.password)
		db.Exec("INSERT IGNORE INTO users (username, password, role, name) VALUES (?, ?, ?, ?)",
			u.username, hashedPassword, u.role, u.name)
	}

	// 插入测试课程（带时间、教室信息）
	var teacherID1, teacherID2 int
	db.QueryRow("SELECT id FROM users WHERE role='teacher' AND username='teacher1' LIMIT 1").Scan(&teacherID1)
	db.QueryRow("SELECT id FROM users WHERE role='teacher' AND username='teacher2' LIMIT 1").Scan(&teacherID2)
	
	if teacherID1 > 0 {
		db.Exec(`INSERT IGNORE INTO courses 
			(teacher_id, name, description, capacity, day_of_week, start_time, end_time, classroom) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			teacherID1, "Go语言开发", "学习Go语言编程", 30, 1, "09:00", "11:00", "A101")
		db.Exec(`INSERT IGNORE INTO courses 
			(teacher_id, name, description, capacity, day_of_week, start_time, end_time, classroom) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			teacherID1, "数据库设计", "MySQL数据库设计", 25, 1, "14:00", "16:00", "A102")
	}
	if teacherID2 > 0 {
		db.Exec(`INSERT IGNORE INTO courses 
			(teacher_id, name, description, capacity, day_of_week, start_time, end_time, classroom) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			teacherID2, "Web开发", "前端与后端开发", 35, 1, "09:00", "11:00", "B201")
	}

	return nil
}

// WebHandler Web处理器
type WebHandler struct {
	service *Service
	tmpl    *template.Template
}

func NewWebHandler(service *Service) (*WebHandler, error) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		return nil, fmt.Errorf("解析模板失败: %w", err)
	}
	return &WebHandler{service: service, tmpl: tmpl}, nil
}

func (h *WebHandler) IndexPage(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// APIHandler API处理器
type APIHandler struct {
	service *Service
}

func NewAPIHandler(service *Service) *APIHandler {
	return &APIHandler{service: service}
}

func (h *APIHandler) LoginAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if username == "" || password == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "用户名和密码不能为空"})
		return
	}

	user, err := h.service.GetUserByUsername(username)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "用户名或密码错误"})
		return
	}

	if !CheckPassword(password, user.Password) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "用户名或密码错误"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "user": user})
}

func (h *APIHandler) RegisterAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	role := strings.TrimSpace(r.FormValue("role"))
	name := strings.TrimSpace(r.FormValue("name"))

	user, err := h.service.RegisterUser(username, password, role, name)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "user": user})
}

func (h *APIHandler) ListCoursesAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	role := r.URL.Query().Get("role")
	userID, _ := strconv.Atoi(r.URL.Query().Get("user_id"))

	courses, err := h.service.ListCourses(role, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": courses})
}

func (h *APIHandler) EnrollCourseAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, err := strconv.Atoi(r.FormValue("student_id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "学生ID无效"})
		return
	}

	courseID, err := strconv.Atoi(r.FormValue("course_id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "课程ID无效"})
		return
	}

	err = h.service.EnrollCourse(studentID, courseID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (h *APIHandler) DropCourseAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, err := strconv.Atoi(r.FormValue("student_id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "学生ID无效"})
		return
	}

	courseID, err := strconv.Atoi(r.FormValue("course_id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "课程ID无效"})
		return
	}

	err = h.service.DropCourse(studentID, courseID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true})
}

func (h *APIHandler) GetStudentCoursesAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	studentID, err := strconv.Atoi(r.URL.Query().Get("student_id"))
	if err != nil {
		http.Error(w, "学生ID无效", http.StatusBadRequest)
		return
	}

	courses, err := h.service.GetStudentCourses(studentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "data": courses})
}

func (h *APIHandler) CreateCourseAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	teacherID, err := strconv.Atoi(r.FormValue("teacher_id"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "教师ID无效"})
		return
	}

	dayOfWeek, err := strconv.Atoi(r.FormValue("day_of_week"))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "星期数无效"})
		return
	}

	course := &Course{
		TeacherID:   teacherID,
		Name:        strings.TrimSpace(r.FormValue("name")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Capacity:    parseInt(r.FormValue("capacity"), 30),
		DayOfWeek:   dayOfWeek,
		StartTime:   strings.TrimSpace(r.FormValue("start_time")),
		EndTime:     strings.TrimSpace(r.FormValue("end_time")),
		Classroom:   strings.TrimSpace(r.FormValue("classroom")),
	}

	err = h.service.CreateCourse(course)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "course": course})
}

func parseInt(s string, defaultValue int) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return val
}

func main() {
	dsn := "root:password@tcp(localhost:3306)/course_system?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("打开数据库连接失败:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	if err := initDatabase(db); err != nil {
		log.Fatal("初始化数据库失败:", err)
	}

	service := NewService(db)
	webHandler, err := NewWebHandler(service)
	if err != nil {
		log.Fatal("创建Web处理器失败:", err)
	}
	apiHandler := NewAPIHandler(service)

	r := mux.NewRouter()
	r.HandleFunc("/", webHandler.IndexPage)
	r.HandleFunc("/api/login", apiHandler.LoginAPI).Methods("POST")
	r.HandleFunc("/api/register", apiHandler.RegisterAPI).Methods("POST")
	r.HandleFunc("/api/courses", apiHandler.ListCoursesAPI).Methods("GET")
	r.HandleFunc("/api/enroll", apiHandler.EnrollCourseAPI).Methods("POST")
	r.HandleFunc("/api/drop", apiHandler.DropCourseAPI).Methods("POST")
	r.HandleFunc("/api/my-courses", apiHandler.GetStudentCoursesAPI).Methods("GET")
	r.HandleFunc("/api/courses/create", apiHandler.CreateCourseAPI).Methods("POST")

	fmt.Println("服务器启动在 http://localhost:8080")
	fmt.Println("测试账号: student1/123456 (学生), teacher1/123456 (教师)")
	log.Fatal(http.ListenAndServe(":8080", r))
}

/*
测试方法：

1. 启动 MySQL：
   docker run -d --name mysql -e MYSQL_ROOT_PASSWORD=password -p 3306:3306 mysql:8.0

2. 运行程序：
   go run main.go

3. 访问 http://localhost:8080

4. 测试账号：
   - 学生: student1 / 123456
   - 教师: teacher1 / 123456

5. API 测试：
   # 登录
   curl -X POST http://localhost:8080/api/login -d "username=student1&password=123456"
   
   # 获取课程列表
   curl http://localhost:8080/api/courses?role=student
   
   # 选课
   curl -X POST http://localhost:8080/api/enroll -d "student_id=1&course_id=1"
   
   # 查看我的课程
   curl http://localhost:8080/api/my-courses?student_id=1

安装依赖：
go get github.com/go-sql-driver/mysql
go get github.com/gorilla/mux
go get golang.org/x/crypto/bcrypt
*/
