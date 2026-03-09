package llm

import (
	"GoSearch/config"
	"GoSearch/internal/pipeline/model"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed prompt.txt
var promptTemplate string
var LLMClient *openai.Client

func InitLLM() error {
	c := config.Cfg.LLM
	apiKey := os.Getenv("DASHSCOPE_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("DASHSCOPE_API_KEY is not set")
	}
	if strings.TrimSpace(promptTemplate) == "" {
		return fmt.Errorf("promptTemplate 为null,请检查embed路径")
	}
	//初始化客户端
	client :=
		openai.NewClient(option.WithAPIKey(apiKey),
			option.WithBaseURL(c.BaseURL))
	LLMClient = &client
	fmt.Println("LLM Init")
	return nil
}
func AnalyzeQuery(ctx context.Context, query string, baseTokens []string) (*model.LLMResponse, error) {
	if LLMClient == nil {
		return nil, fmt.Errorf("LLM客户端没有被初始化")
	}
	//Construct Prompt
	userData := fmt.Sprintf("Query: %s\nTokens: %v", query, baseTokens)
	//Chat Request
	chatCompletion, err := LLMClient.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			//设为模板
			openai.SystemMessage(promptTemplate),
			openai.UserMessage(userData),
		},
		Model:       "qwen-long-latest",
		MaxTokens:   openai.Int(256),
		Temperature: openai.Float(0.1),
	},
	)
	if err != nil {
		return nil, fmt.Errorf("LLM 调用失败: %w", err)
	}
	var response model.LLMResponse
	msg := chatCompletion.Choices[0].Message
	if msg.Content == "" {
		return nil, fmt.Errorf("LLM 返回空内容")
	}
	content := msg.Content
	if err := json.Unmarshal([]byte(content), &response); err != nil {
		return nil, fmt.Errorf("Unmarshal Content Failed：%w,原始内容：%s", err, content)
	}
	return &response, nil
}
