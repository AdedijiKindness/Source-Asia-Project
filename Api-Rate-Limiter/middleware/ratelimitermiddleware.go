package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Counter struct {
	Count              int
	TotalReqPerUser    int
	TotalAcceptedCount int
	RejectedReqCount   int
	StartTime          time.Time
}

type RateLimiter struct {
	MaxRequestPerWindow int
	RateLimitWindow     time.Duration
	mu                  sync.Mutex
	UserIDrequest       map[string]*Counter
}

type UserData struct {
	Userid  string `json:"user_id"`
	Payload gin.H  `json:"payload"`
}

func NewRateLimiter(requests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		MaxRequestPerWindow: requests,
		RateLimitWindow:     window,
		UserIDrequest:       make(map[string]*Counter),
	}
}

func (r *RateLimiter) LimitMiddleWare() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var data UserData
		err := ctx.ShouldBindBodyWithJSON(&data)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"error":   "bad_request",
				"message": err.Error(),
			})
			return
		} else if data.Userid == "" {
			ctx.AbortWithStatusJSON(400, gin.H{
				"status":  "error",
				"error":   "invalid_request",
				"message": "user_id is required and must be a non-empty string",
			})
			return

		} else if data.Payload == nil {
			ctx.AbortWithStatusJSON(400, gin.H{
				"status":  "error",
				"error":   "invalid_request",
				"message": "payload is required",
			})
			return
		} else {
			now := time.Now()

			r.mu.Lock()
			defer r.mu.Unlock()
			info, exists := r.UserIDrequest[data.Userid]
			if !exists {
				info = &Counter{Count: 1, TotalAcceptedCount: 1, RejectedReqCount: 0, TotalReqPerUser: 1, StartTime: now}
				r.UserIDrequest[data.Userid] = info
				ctx.JSON(200, gin.H{
					"status":  "accepted",
					"message": "Request received successfully",
					"user_id": data.Userid,
					"payload": data.Payload,
				})
				return
			}

			if now.Sub(info.StartTime) >= r.RateLimitWindow {
				info.StartTime = now
				info.Count = 0
			}

			if info.Count >= r.MaxRequestPerWindow {
				info.RejectedReqCount++
				info.TotalReqPerUser++
				retryAfter := r.RateLimitWindow - now.Sub(info.StartTime)
				if retryAfter < 0 {
					retryAfter = 0
				}
				ctx.AbortWithStatusJSON(429, gin.H{
					"status":              "rejected",
					"error":               "rate_limit_exceeded",
					"message":             "Request limit reached for this window",
					"user_id":             data.Userid,
					"retry_after_seconds": int(retryAfter / time.Second),
				})
				return
			}

			info.Count++
			info.TotalAcceptedCount++
			info.TotalReqPerUser++
			ctx.JSON(200, gin.H{
				"status":  "accepted",
				"message": "Request received successfully",
				"user_id": data.Userid,
				"payload": data.Payload,
			})
			return

		}

	}

}

func (r *RateLimiter) StatsMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		UserId := ctx.Param("userid")
		r.mu.Lock()
		defer r.mu.Unlock()
		info, exists := r.UserIDrequest[UserId]
		if !exists {
			ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{
				"msg": "User Not Found",
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"status":                  "ok",
			"window_duration_seconds": 60,
			"user_id":                 UserId,
			"total_accepted_requests": info.TotalAcceptedCount,
			"total_rejected_requests": info.RejectedReqCount,
			"accepted_current_window": info.Count,
			"window_resets_at":        info.StartTime.Add(r.RateLimitWindow).Format("2006-01-02 15:04:05"),
			"total_user_requests":     info.TotalReqPerUser,
		})
		return

	}
}
