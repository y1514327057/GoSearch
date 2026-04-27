package api

import (
	"GoSearch/enum"
	"GoSearch/internal/pipeline"
	"GoSearch/internal/pipeline/model"
	"GoSearch/internal/searchcontext"
	"GoSearch/internal/searchcontextdetect"
	"GoSearch/internal/searchcontextv2"
	"GoSearch/mysearchengine"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
type SearchInternalResponse struct {
	Code    int                       `json:"code"`
	Message string                    `json:"message"`
	Data    []mysearchengine.Document `json:"data"`
}

func SetupHandler(pipeline *pipeline.Pipeline, engine *mysearchengine.SimpleEngine) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/search", search(pipeline))
	mux.HandleFunc("/adddoc", addDoc(engine))
	mux.HandleFunc("/deldoc", delDoc(engine))
	return mux
}
func SetupHandlerV2(pipeline *pipeline.PipelineV2, engine *mysearchengine.SimpleEngine) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/searchv2", searchV2(pipeline))
	return mux
}

// 恶意文本检测请求
func DetectHandler(pipeline *pipeline.PipelineDetect) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/detect", detectFile(pipeline))
	return mux
}
func detectFile(pipeline *pipeline.PipelineDetect) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if r.Method != http.MethodPost {
			http.Error(w, "Only Post allowed", http.StatusMethodNotAllowed)
			return
		}
		var req model.DetectRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		if req.Text == "" {
			http.Error(w, "Text is empty", http.StatusBadRequest)
			return
		}
		var searchcontext searchcontextdetect.SearchContextDetect
		searchcontext.Text = req.Text
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		searchcontext.Ctx = ctx
		if err := pipeline.EngineRunDetect(&searchcontext); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"error": err.Error(),
			})
			return
		}
		if searchcontext.Abort {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(model.DetectResponse{
				IsMalicious: searchcontext.IsMalicious,
				Reason:      searchcontext.Reason,
			})
			//提前退出
			return
		}
		//Ignore Fallback 不完美的数据+降级保底策略
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		resp := model.DetectResponse{
			IsMalicious: searchcontext.IsMalicious,
			Reason:      searchcontext.Reason,
		}
		json.NewEncoder(w).Encode(resp)
	}
}
func search(pipeline *pipeline.Pipeline) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
			return
		}
		var req searchcontext.SearchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}
		//参数校验
		if str := validateAndFill(&req); str != "" {
			http.Error(w, "Validate For Params is Wrong:"+str, http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		//将Request放到Context中
		sc := &searchcontext.SearchContext{
			Ctx:        ctx, //超时控制
			Cancel:     cancel,
			RawRequest: &req,
		}
		sc.RuntimeParams.Types = req.Types
		sc.RuntimeParams.SortStrategy = req.SortBy
		sc.RuntimeParams.Limit = req.Limit
		sc.RuntimeParams.Page = req.Page
		err := pipeline.EngineRun(sc)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"error": err.Error(),
			})
			return
		}
		//中止策略 不需要返回数据
		if sc.Abort {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(searchcontext.SearchResponse{
				Total: 0,
				Data:  []any{},
				Extra: "Due to Abort Strategy,Data is nil:" + sc.AbortedReason,
			})
			//提前退出
			return
		}
		//Ignore Fallback 不完美的数据+降级保底策略
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "    ")
		//搜索结果返回
		var tmpResp SearchInternalResponse
		tmpResp.Code = http.StatusOK
		tmpResp.Message = "Search Successfully"
		tmpResp.Data = sc.State.TextDocs
		encoder.Encode(tmpResp)
	}
}
func addDoc(engine *mysearchengine.SimpleEngine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if r.Method != http.MethodPost {
			http.Error(w, "Method is Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		//传的是一个文档
		var docs []mysearchengine.Document
		if err := json.NewDecoder(r.Body).Decode(&docs); err != nil {
			http.Error(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
			return
		}
		//允许添加失败
		successCount := 0
		for _, doc := range docs {
			if err := engine.AddDocument(doc); err != nil {
				log.Printf("Add Document Failed:%v", err)
				continue
			}
			successCount++
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		finalResponse := APIResponse{
			Code:    http.StatusCreated,
			Message: "Add Successfully",
			Data: struct {
				Total        int `json:"total"`
				SuccessCount int `json:"success_count"`
			}{
				Total:        len(docs),
				SuccessCount: successCount,
			},
		}
		json.NewEncoder(w).Encode(finalResponse)
	}
}
func delDoc(engine *mysearchengine.SimpleEngine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if r.Method != http.MethodDelete {
			http.Error(w, "Method is Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		//要删除的docIds
		var docIds []string
		if err := json.NewDecoder(r.Body).Decode(&docIds); err != nil {
			http.Error(w, "Json Decode Failed,Data IS NOT Validate", http.StatusBadRequest)
			return
		}
		successCount := 0
		for _, docId := range docIds {
			if err := engine.DeleteDocument(docId); err != nil {
				log.Printf("Delete Doc Failed:%v,err:%v", docId, err)
				continue
			}
			successCount++
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		finalResponse := APIResponse{
			Code:    http.StatusOK,
			Message: "Del Successfully",
			Data: struct {
				Total        int `json:"total"`
				SuccessCount int `json:"success_count"`
			}{
				Total:        len(docIds),
				SuccessCount: successCount,
			},
		}
		json.NewEncoder(w).Encode(finalResponse)
	}
}

// Params Check && Params Default Fill
func validateAndFill(req *searchcontext.SearchRequest) string {
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		return "Query String cannot be empty"
	}
	if len(req.Query) > 50 {
		return "Query String it too long(max 50 characters)"
	}
	if req.Limit <= 0 {
		req.Limit = 8
	} else if req.Limit > 20 {
		req.Limit = 20
	}
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Page*req.Limit > 1000 {
		return "Search depth too deep,please refine your pages and your limit"
	}
	return ""
}

// 搜索&推荐
func searchV2(pipeline *pipeline.PipelineV2) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//解析JSON
		var req searchcontextv2.SearchRequestV2
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		sc := &searchcontextv2.SearchContextV2{
			Ctx:    ctx,
			Cancel: cancel,
			UserID: req.UserID,
			Scene:  determineScene(req),
		}
		//填充参数
		sc.RuntimeParams.Types = req.Types
		sc.RuntimeParams.SortStrategy = req.SortBy
		sc.RuntimeParams.Limit = req.Limit
		sc.RuntimeParams.Page = req.Page
		sc.Signals.RawQuery = req.Query
		if err := pipeline.EngineRunV2(sc); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"error": err.Error(),
			})
			return
		}
		if sc.Abort {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(searchcontext.SearchResponse{
				Total: 0,
				Data:  []any{},
				Extra: "Due to Abort Strategy,Data is nil:" + sc.AbortReason,
			})
			//提前退出
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "    ")
		var tmpResp SearchInternalResponse
		tmpResp.Code = http.StatusOK
		tmpResp.Message = "Search Successfully"
		tmpResp.Data = sc.FinalList
		encoder.Encode(tmpResp)
	}
}

// 判断Scene
func determineScene(req searchcontextv2.SearchRequestV2) string {
	if req.Scene != "" {
		return req.Scene
	}
	if strings.TrimSpace(req.Query) != "" {
		return enum.SceneSearch
	}
	if strings.TrimSpace(req.Query) == "" && req.UserID != "" {
		return enum.SceneRecommend
	}
	return enum.SceneHot
}
