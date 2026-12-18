package logger

import "github.com/sirupsen/logrus"

// 业务事件只记录身份、路由、资源及结果，避免记录请求正文、密码或 Cookie。
func ForumEvent(actor int, method, path string, resource string, code uint64) {
	GinLogger.WithFields(logrus.Fields{
		"actor": actor, "method": method, "route": path, "resource": resource, "code": code,
	}).Info("forum")
}
