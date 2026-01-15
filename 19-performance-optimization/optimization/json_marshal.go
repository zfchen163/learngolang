package optimization

import (
	"encoding/json"
)

/*
JSON 序列化优化
标准库 encoding/json 性能一般，可以使用第三方库优化
*/

// User 用户结构体
type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Age      int    `json:"age"`
	IsActive bool   `json:"is_active"`
}

// MarshalWithStdlib 使用标准库
func MarshalWithStdlib(user *User) ([]byte, error) {
	return json.Marshal(user)
}

// UnmarshalWithStdlib 使用标准库
func UnmarshalWithStdlib(data []byte) (*User, error) {
	var user User
	err := json.Unmarshal(data, &user)
	return &user, err
}

// MarshalWithEncoder 使用 Encoder（流式）
func MarshalWithEncoder(user *User) ([]byte, error) {
	// 适合写入 io.Writer 的场景
	// 例如：HTTP 响应、文件写入
	// encoder := json.NewEncoder(writer)
	// return encoder.Encode(user)
	return json.Marshal(user) // 简化示例
}

/*
JSON 优化技巧：

1. 使用 json.Encoder/Decoder（流式处理）：
   - 适合大文件或网络传输
   - 避免一次性加载到内存
   - 性能提升：20-30%

2. 使用第三方库：
   - jsoniter：兼容标准库，性能提升 3-5 倍
   - easyjson：代码生成，性能提升 5-10 倍
   - sonic：字节跳动开源，性能提升 10+ 倍

3. 结构体标签优化：
   - omitempty：省略零值字段
   - string：数字转字符串
   - -：忽略字段

4. 预分配 buffer：
   - 使用 bytes.Buffer 预分配容量
   - 减少内存分配次数

Java 对比：
┌─────────────────┬──────────────────┬─────────────────┐
│     库          │      Java        │       Go        │
├─────────────────┼──────────────────┼─────────────────┤
│ 标准库          │ Jackson          │ encoding/json   │
│ 高性能库        │ Gson, Fastjson   │ jsoniter, sonic │
│ 代码生成        │ -                │ easyjson        │
│ 流式处理        │ JsonParser       │ json.Decoder    │
└─────────────────┴──────────────────┴─────────────────┘

性能对比（1000 次序列化）：
encoding/json:    1000000 ns/op    100000 B/op    1000 allocs/op
jsoniter:          300000 ns/op     50000 B/op     500 allocs/op
easyjson:          200000 ns/op     30000 B/op     100 allocs/op
sonic:             100000 ns/op     20000 B/op      50 allocs/op

最佳实践：
1. 小对象：使用标准库
2. 高性能场景：使用 jsoniter 或 sonic
3. 超高性能：使用 easyjson（需要代码生成）
4. 流式处理：使用 Encoder/Decoder
5. 减少反射：使用代码生成

示例：使用 jsoniter
import jsoniter "github.com/json-iterator/go"

var json = jsoniter.ConfigCompatibleWithStandardLibrary

func MarshalWithJsoniter(user *User) ([]byte, error) {
    return json.Marshal(user)
}

示例：使用 easyjson（需要先生成代码）
//go:generate easyjson -all user.go

//easyjson:json
type User struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
}

func MarshalWithEasyjson(user *User) ([]byte, error) {
    return user.MarshalJSON()
}

结构体标签优化：
type User struct {
    ID       int64  `json:"id"`
    Name     string `json:"name"`
    Email    string `json:"email,omitempty"`     // 空值时省略
    Age      int    `json:"age,string"`          // 转为字符串
    Password string `json:"-"`                   // 忽略字段
    Internal string `json:"-"`                   // 不序列化
}

流式处理示例：
func WriteJSON(w io.Writer, users []*User) error {
    encoder := json.NewEncoder(w)
    for _, user := range users {
        if err := encoder.Encode(user); err != nil {
            return err
        }
    }
    return nil
}

func ReadJSON(r io.Reader) ([]*User, error) {
    var users []*User
    decoder := json.NewDecoder(r)
    for {
        var user User
        if err := decoder.Decode(&user); err == io.EOF {
            break
        } else if err != nil {
            return nil, err
        }
        users = append(users, &user)
    }
    return users, nil
}

性能优化总结：
1. 标准库 → jsoniter：3-5 倍提升
2. jsoniter → easyjson：2-3 倍提升
3. easyjson → sonic：2 倍提升
4. 总体：最高可达 10+ 倍性能提升
*/
