package testdata

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestAddProduct 批量新增商品单元测试
func TestAddProduct(t *testing.T) {
	apiUrl := "http://localhost:8080/api/product/add"
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJVSUQiOjIsImV4cCI6MTc4MzIzODAzMywiaWF0IjoxNzgyNjMzMjMzfQ.aFk-ZtQG_yVG1HJ8Xh3dhdKmMT_BCpsZ5mxajZcpOdU"

	// 复用客户端，不用循环内重复创建
	client := &http.Client{}

	// 9 ~ 100 批量创建商品
	for i := 9; i <= 100; i++ {
		// 构造JSON字符串，Go无模板插值，用Sprintf拼接
		jsonStr := fmt.Sprintf(`{
			"name":"射灯%d",
			"price":100.0,
			"stock":100,
			"image":"999",
			"desc":"灯描述 %d",
			"status":1
		}`, i, i)
		payload := strings.NewReader(jsonStr)

		// 构建请求
		req, err := http.NewRequest(http.MethodPost, apiUrl, payload)
		if err != nil {
			t.Fatalf("创建请求失败 i=%d, err=%v", i, err)
		}

		// 请求头
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Apifox/1.0.0 (https://apifox.com)")
		req.Header.Set("Accept", "*/*")

		// 发送请求
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("请求接口失败 i=%d, err=%v", i, err)
		}

		// 读取返回体
		bodyByte, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close() // 必须关闭流，防止句柄泄漏
		if err != nil {
			t.Fatalf("读取响应失败 i=%d, err=%v", i, err)
		}

		// 打印结果
		t.Logf("【第%d号商品】响应码：%d，返回：%s", i, resp.StatusCode, string(bodyByte))

		// 可选：解析返回JSON判断是否成功
		var resMap map[string]any
		_ = json.Unmarshal(bodyByte, &resMap)
		if code, ok := resMap["code"].(float64); ok && code != 0 {
			t.Errorf("商品%d创建失败，返回msg:%s", i, resMap["msg"])
		}
	}
	t.Log("批量商品添加测试执行完毕")
}