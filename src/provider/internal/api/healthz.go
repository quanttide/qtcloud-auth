package api

import "net/http"

// Healthz 存活检查：免鉴权，FC 与 k8s 探活打这个路径。只回状态，不带账号与配置细节。
func Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
