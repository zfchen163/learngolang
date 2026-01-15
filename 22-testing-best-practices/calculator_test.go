package main

import "testing"

/*
表驱动测试（Table-Driven Tests）
Go 的最佳实践，简洁高效
*/

// TestAdd 测试加法（表驱动）
func TestAdd(t *testing.T) {
	calc := &Calculator{}

	// 测试用例表
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"正数相加", 2, 3, 5},
		{"负数相加", -2, -3, -5},
		{"正负相加", 5, -3, 2},
		{"零值相加", 0, 0, 0},
		{"大数相加", 1000, 2000, 3000},
	}

	// 遍历测试用例
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%d, %d) = %d; want %d",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestDivide 测试除法（包含错误处理）
func TestDivide(t *testing.T) {
	calc := &Calculator{}

	tests := []struct {
		name        string
		a, b        int
		expected    int
		expectError bool
	}{
		{"正常除法", 10, 2, 5, false},
		{"除以零", 10, 0, 0, true},
		{"负数除法", -10, 2, -5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.Divide(tt.a, tt.b)

			if tt.expectError {
				if err == nil {
					t.Errorf("Divide(%d, %d) expected error, got nil",
						tt.a, tt.b)
				}
			} else {
				if err != nil {
					t.Errorf("Divide(%d, %d) unexpected error: %v",
						tt.a, tt.b, err)
				}
				if result != tt.expected {
					t.Errorf("Divide(%d, %d) = %d; want %d",
						tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

// BenchmarkAdd 性能测试
func BenchmarkAdd(b *testing.B) {
	calc := &Calculator{}
	for i := 0; i < b.N; i++ {
		calc.Add(2, 3)
	}
}

// BenchmarkDivide 除法性能测试
func BenchmarkDivide(b *testing.B) {
	calc := &Calculator{}
	for i := 0; i < b.N; i++ {
		calc.Divide(10, 2)
	}
}

/*
表驱动测试优势：
1. 易于添加新测试用例
2. 测试逻辑清晰
3. 减少重复代码
4. 易于维护

Java 对比：
@ParameterizedTest
@CsvSource({"2, 3, 5", "-2, -3, -5"})
void testAdd(int a, int b, int expected) {
    assertEquals(expected, calculator.add(a, b));
}

Go 的表驱动测试更简洁，无需注解。
*/
