package rustcgo

/*
#cgo LDFLAGS: -L${SRCDIR}/.. -lrust_filter -lws2_32 -luserenv -lntdll -lbcrypt
#include <stdlib.h>
#include <stdint.h>

char* rust_filter_check(const uint8_t* ptr, size_t len);
void rust_filter_free_string(char* s);
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"unsafe"
)

type MatchResult struct {
	Word  string `json:"word"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}
type Result struct {
	HasSensitive bool
	Matches      []MatchResult
}

func Detect(content string) (*Result, error) {
	if content == "" {
		return &Result{HasSensitive: false}, nil
	}

	// 1. 获取字符串的底层指针（零拷贝，非常适合几千字的论文）
	ptr := (*C.uint8_t)(unsafe.Pointer(unsafe.StringData(content)))
	length := C.size_t(len(content))

	// 2. 调用 Rust 引擎
	cStr := C.rust_filter_check(ptr, length)
	if cStr == nil {
		return nil, fmt.Errorf("rust filter returned null")
	}

	// 3. 必须：使用 defer 确保 Rust 侧分配的 C 内存被释放
	defer C.rust_filter_free_string(cStr)

	// 4. 将 C 字符串转为 Go 字符串并解析 JSON
	goJson := C.GoString(cStr)

	var matches []MatchResult
	if err := json.Unmarshal([]byte(goJson), &matches); err != nil {
		return nil, fmt.Errorf("failed to parse rust response: %w", err)
	}

	return &Result{
		HasSensitive: len(matches) > 0,
		Matches:      matches,
	}, nil
}
