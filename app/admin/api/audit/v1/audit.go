package v1

import "github.com/gogf/gf/v2/frame/g"

type Item struct {
	Id            int64  `json:"id"`
	ActorId       int64  `json:"actorId"`
	ActorUsername string `json:"actorUsername"`
	Action        string `json:"action"`
	Resource      string `json:"resource"`
	ResourceId    string `json:"resourceId"`
	Result        string `json:"result"`
	Ip            string `json:"ip"`
	UserAgent     string `json:"userAgent"`
	RequestId     string `json:"requestId"`
	Detail        string `json:"detail"`
	CreatedAt     string `json:"createdAt"`
}

type ListReq struct {
	g.Meta    `path:"/audit-logs" method:"get" tags:"Audit" summary:"审计日志"`
	ActorID   int64  `json:"actorId"`
	Action    string `json:"action"`
	Result    string `json:"result"`
	StartTime string `json:"startTime" dc:"RFC3339 或 2006-01-02 15:04:05"`
	EndTime   string `json:"endTime"`
	Page      int    `json:"page" d:"1"`
	PageSize  int    `json:"pageSize" d:"20"`
}

type ListRes struct {
	Total int    `json:"total"`
	List  []Item `json:"list"`
}
