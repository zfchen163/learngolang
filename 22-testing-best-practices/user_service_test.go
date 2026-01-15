package main

import (
	"errors"
	"testing"
)

/*
Mock 测试
使用 Mock 对象隔离依赖
*/

// MockUserRepository Mock 用户仓库
type MockUserRepository struct {
	users map[int]*User
	err   error
}

// GetUser Mock 实现
func (m *MockUserRepository) GetUser(id int) (*User, error) {
	if m.err != nil {
		return nil, m.err
	}
	user, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// SaveUser Mock 实现
func (m *MockUserRepository) SaveUser(user *User) error {
	if m.err != nil {
		return m.err
	}
	m.users[user.ID] = user
	return nil
}

// TestGetUserName 测试获取用户名
func TestGetUserName(t *testing.T) {
	// 准备 Mock 数据
	mockRepo := &MockUserRepository{
		users: map[int]*User{
			1: {ID: 1, Name: "Alice", Age: 25},
			2: {ID: 2, Name: "Bob", Age: 17},
		},
	}

	service := NewUserService(mockRepo)

	tests := []struct {
		name        string
		userID      int
		expected    string
		expectError bool
	}{
		{"存在的用户", 1, "Alice", false},
		{"另一个用户", 2, "Bob", false},
		{"不存在的用户", 999, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := service.GetUserName(tt.userID)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if name != tt.expected {
					t.Errorf("got %s, want %s", name, tt.expected)
				}
			}
		})
	}
}

// TestIsAdult 测试是否成年
func TestIsAdult(t *testing.T) {
	mockRepo := &MockUserRepository{
		users: map[int]*User{
			1: {ID: 1, Name: "Alice", Age: 25},
			2: {ID: 2, Name: "Bob", Age: 17},
		},
	}

	service := NewUserService(mockRepo)

	tests := []struct {
		name     string
		userID   int
		expected bool
	}{
		{"成年用户", 1, true},
		{"未成年用户", 2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isAdult, err := service.IsAdult(tt.userID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if isAdult != tt.expected {
				t.Errorf("got %v, want %v", isAdult, tt.expected)
			}
		})
	}
}

// TestUserServiceWithError 测试错误处理
func TestUserServiceWithError(t *testing.T) {
	// Mock 返回错误
	mockRepo := &MockUserRepository{
		err: errors.New("database error"),
	}

	service := NewUserService(mockRepo)

	_, err := service.GetUserName(1)
	if err == nil {
		t.Error("expected error, got nil")
	}
}

/*
Mock 测试最佳实践：

1. 使用接口隔离依赖
2. 创建 Mock 实现
3. 测试各种场景（成功、失败、边界）
4. 使用 gomock 自动生成 Mock（可选）

使用 gomock：
//go:generate mockgen -destination=mocks/mock_repository.go -package=mocks . UserRepository

Java 对比：
@Mock
private UserRepository userRepository;

@InjectMocks
private UserService userService;

when(userRepository.getUser(1))
    .thenReturn(new User(1, "Alice", 25));

Go 的 Mock 更简单，手动创建或使用 gomock。
*/
