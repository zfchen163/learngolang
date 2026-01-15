package main

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// setupTestDB 创建测试数据库连接
func setupTestDB(t *testing.T) *sql.DB {
	// 使用内存数据库或测试数据库
	dsn := "root:password@tcp(localhost:3306)/course_system_test?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Skipf("跳过测试：无法连接数据库: %v", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("跳过测试：数据库连接失败: %v", err)
		return nil
	}

	// 初始化测试数据库
	if err := initDatabase(db); err != nil {
		t.Fatalf("初始化测试数据库失败: %v", err)
	}

	return db
}

// TestHashPassword 测试密码加密
func TestHashPassword(t *testing.T) {
	password := "test123456"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("密码加密失败: %v", err)
	}

	if hash == password {
		t.Error("密码未加密")
	}

	if len(hash) == 0 {
		t.Error("哈希值为空")
	}
}

// TestCheckPassword 测试密码验证
func TestCheckPassword(t *testing.T) {
	password := "test123456"
	hash, _ := HashPassword(password)

	if !CheckPassword(password, hash) {
		t.Error("密码验证失败")
	}

	if CheckPassword("wrongpassword", hash) {
		t.Error("错误密码应该验证失败")
	}
}

// TestValidateInput 测试输入验证
func TestValidateInput(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		password  string
		expectErr bool
	}{
		{"有效输入", "testuser", "password123", false},
		{"用户名为空", "", "password123", true},
		{"密码为空", "testuser", "", true},
		{"用户名太短", "ab", "password123", true},
		{"用户名太长", "a" + string(make([]byte, 51)), "password123", true},
		{"密码太短", "testuser", "12345", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInput(tt.username, tt.password)
			if tt.expectErr && err == nil {
				t.Errorf("期望错误但未返回错误")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("不期望错误但返回了错误: %v", err)
			}
		})
	}
}

// TestService_RegisterUser 测试用户注册
func TestService_RegisterUser(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	tests := []struct {
		name      string
		username  string
		password  string
		role      string
		nameField string
		expectErr bool
	}{
		{"成功注册学生", "newstudent", "password123", "student", "新学生", false},
		{"成功注册教师", "newteacher", "password123", "teacher", "新教师", false},
		{"用户名已存在", "student1", "password123", "student", "学生", true},
		{"无效角色", "testuser", "password123", "invalid", "用户", true},
		{"用户名为空", "", "password123", "student", "学生", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.RegisterUser(tt.username, tt.password, tt.role, tt.nameField)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
				if user == nil {
					t.Error("用户对象为空")
				}
				if user != nil && user.Username != tt.username {
					t.Errorf("用户名不匹配: got %s, want %s", user.Username, tt.username)
				}
			}
		})
	}
}

// TestService_GetUserByUsername 测试获取用户
func TestService_GetUserByUsername(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	tests := []struct {
		name      string
		username  string
		expectErr bool
	}{
		{"存在的用户", "student1", false},
		{"不存在的用户", "nonexistent", true},
		{"用户名为空", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.GetUserByUsername(tt.username)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
				if user == nil {
					t.Error("用户对象为空")
				}
				if user != nil && user.Username != tt.username {
					t.Errorf("用户名不匹配: got %s, want %s", user.Username, tt.username)
				}
			}
		})
	}
}

// TestService_ListCourses 测试列出课程
func TestService_ListCourses(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取教师ID
	var teacherID int
	db.QueryRow("SELECT id FROM users WHERE role='teacher' LIMIT 1").Scan(&teacherID)

	tests := []struct {
		name      string
		role      string
		userID    int
		expectErr bool
	}{
		{"学生查看课程", "student", 0, false},
		{"教师查看课程", "teacher", teacherID, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			courses, err := service.ListCourses(tt.role, tt.userID)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
				if courses == nil {
					t.Error("课程列表为空")
				}
			}
		})
	}
}

// TestService_CreateCourse 测试创建课程
func TestService_CreateCourse(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取教师ID
	var teacherID int
	db.QueryRow("SELECT id FROM users WHERE role='teacher' LIMIT 1").Scan(&teacherID)

	tests := []struct {
		name      string
		course    *Course
		expectErr bool
	}{
		{
			"成功创建课程",
			&Course{
				TeacherID:   teacherID,
				Name:        "测试课程",
				Description: "这是一个测试课程",
				Capacity:    30,
				DayOfWeek:   2,
				StartTime:   "10:00",
				EndTime:     "12:00",
				Classroom:   "C101",
			},
			false,
		},
		{
			"课程名称为空",
			&Course{
				TeacherID:   teacherID,
				Name:        "",
				Description: "描述",
				Capacity:    30,
				DayOfWeek:   2,
				StartTime:   "10:00",
				EndTime:     "12:00",
				Classroom:   "C101",
			},
			true,
		},
		{
			"容量无效",
			&Course{
				TeacherID:   teacherID,
				Name:        "测试课程",
				Description: "描述",
				Capacity:    -1,
				DayOfWeek:   2,
				StartTime:   "10:00",
				EndTime:     "12:00",
				Classroom:   "C101",
			},
			true,
		},
		{
			"星期数无效",
			&Course{
				TeacherID:   teacherID,
				Name:        "测试课程",
				Description: "描述",
				Capacity:    30,
				DayOfWeek:   8,
				StartTime:   "10:00",
				EndTime:     "12:00",
				Classroom:   "C101",
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.CreateCourse(tt.course)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
				if tt.course.ID == 0 {
					t.Error("课程ID未设置")
				}
			}
		})
	}
}

// TestService_EnrollCourse 测试选课
func TestService_EnrollCourse(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取学生ID和课程ID
	var studentID, courseID int
	db.QueryRow("SELECT id FROM users WHERE role='student' LIMIT 1").Scan(&studentID)
	db.QueryRow("SELECT id FROM courses LIMIT 1").Scan(&courseID)

	if studentID == 0 || courseID == 0 {
		t.Skip("跳过测试：缺少测试数据")
		return
	}

	tests := []struct {
		name      string
		studentID int
		courseID  int
		expectErr bool
		setup     func() // 测试前的设置
	}{
		{
			"成功选课",
			studentID,
			courseID,
			false,
			func() {
				// 确保学生未选此课程
				db.Exec("DELETE FROM enrollments WHERE student_id=? AND course_id=?", studentID, courseID)
			},
		},
		{
			"重复选课",
			studentID,
			courseID,
			true,
			func() {
				// 先选一次课
				db.Exec("INSERT IGNORE INTO enrollments (student_id, course_id, status) VALUES (?, ?, 'enrolled')",
					studentID, courseID)
			},
		},
		{
			"学生ID无效",
			0,
			courseID,
			true,
			func() {},
		},
		{
			"课程ID无效",
			studentID,
			0,
			true,
			func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			err := service.EnrollCourse(tt.studentID, tt.courseID)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
			}
		})
	}
}

// TestService_DropCourse 测试退课
func TestService_DropCourse(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取学生ID和课程ID
	var studentID, courseID int
	db.QueryRow("SELECT id FROM users WHERE role='student' LIMIT 1").Scan(&studentID)
	db.QueryRow("SELECT id FROM courses LIMIT 1").Scan(&courseID)

	if studentID == 0 || courseID == 0 {
		t.Skip("跳过测试：缺少测试数据")
		return
	}

	tests := []struct {
		name      string
		studentID int
		courseID  int
		expectErr bool
		setup     func() // 测试前的设置
	}{
		{
			"成功退课",
			studentID,
			courseID,
			false,
			func() {
				// 先选课
				db.Exec("INSERT IGNORE INTO enrollments (student_id, course_id, status) VALUES (?, ?, 'enrolled')",
					studentID, courseID)
			},
		},
		{
			"未选课",
			studentID,
			courseID,
			true,
			func() {
				// 确保未选课
				db.Exec("DELETE FROM enrollments WHERE student_id=? AND course_id=?", studentID, courseID)
			},
		},
		{
			"学生ID无效",
			0,
			courseID,
			true,
			func() {},
		},
		{
			"课程ID无效",
			studentID,
			0,
			true,
			func() {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			err := service.DropCourse(tt.studentID, tt.courseID)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
			}
		})
	}
}

// TestService_GetStudentCourses 测试获取学生选课列表
func TestService_GetStudentCourses(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取学生ID
	var studentID int
	db.QueryRow("SELECT id FROM users WHERE role='student' LIMIT 1").Scan(&studentID)

	if studentID == 0 {
		t.Skip("跳过测试：缺少测试数据")
		return
	}

	tests := []struct {
		name      string
		studentID int
		expectErr bool
	}{
		{"成功获取选课列表", studentID, false},
		{"学生ID无效", 0, true},
		{"不存在的学生", 99999, false}, // 应该返回空列表而不是错误
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			courses, err := service.GetStudentCourses(tt.studentID)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
				if courses == nil {
					t.Error("选课列表为空")
				}
			}
		})
	}
}

// TestService_TimeConflict 测试时间冲突检查
func TestService_TimeConflict(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	service := NewService(db)

	// 获取教师ID
	var teacherID int
	db.QueryRow("SELECT id FROM users WHERE role='teacher' LIMIT 1").Scan(&teacherID)

	// 创建第一个课程
	course1 := &Course{
		TeacherID:   teacherID,
		Name:        "课程1",
		Description: "描述1",
		Capacity:    30,
		DayOfWeek:   1,
		StartTime:   "09:00",
		EndTime:     "11:00",
		Classroom:   "A101",
	}
	service.CreateCourse(course1)

	// 测试时间冲突
	tests := []struct {
		name      string
		course    *Course
		expectErr bool
	}{
		{
			"时间冲突（重叠）",
			&Course{
				TeacherID:   teacherID,
				Name:        "课程2",
				Description: "描述2",
				Capacity:    30,
				DayOfWeek:   1,
				StartTime:   "10:00",
				EndTime:     "12:00",
				Classroom:   "A102",
			},
			true,
		},
		{
			"时间不冲突（不同时间）",
			&Course{
				TeacherID:   teacherID,
				Name:        "课程3",
				Description: "描述3",
				Capacity:    30,
				DayOfWeek:   1,
				StartTime:   "14:00",
				EndTime:     "16:00",
				Classroom:   "A103",
			},
			false,
		},
		{
			"时间不冲突（不同天）",
			&Course{
				TeacherID:   teacherID,
				Name:        "课程4",
				Description: "描述4",
				Capacity:    30,
				DayOfWeek:   2,
				StartTime:   "09:00",
				EndTime:     "11:00",
				Classroom:   "A104",
			},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.CreateCourse(tt.course)
			if tt.expectErr {
				if err == nil {
					t.Errorf("期望错误但未返回错误")
				}
			} else {
				if err != nil {
					t.Errorf("不期望错误但返回了错误: %v", err)
				}
			}
		})
	}
}
