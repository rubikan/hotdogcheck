package server

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type requestMetricKey struct {
	Method string
	Path   string
	Status int
}

type requestDurationKey struct {
	Method string
	Path   string
}

type serviceMetrics struct {
	mu sync.Mutex

	httpRequestsTotal    map[requestMetricKey]uint64
	httpRequestDurMS     map[requestDurationKey]uint64
	httpRequestCountByEP map[requestDurationKey]uint64

	classifyOutcomesTotal map[string]uint64
	classifyErrorsTotal   map[string]uint64
	classifyRateLimited   uint64
}

func newServiceMetrics() *serviceMetrics {
	return &serviceMetrics{
		httpRequestsTotal:     map[requestMetricKey]uint64{},
		httpRequestDurMS:      map[requestDurationKey]uint64{},
		httpRequestCountByEP:  map[requestDurationKey]uint64{},
		classifyOutcomesTotal: map[string]uint64{},
		classifyErrorsTotal:   map[string]uint64{},
	}
}

func (m *serviceMetrics) observeHTTPRequest(method, path string, status int, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	requestKey := requestMetricKey{
		Method: method,
		Path:   path,
		Status: status,
	}
	durationKey := requestDurationKey{
		Method: method,
		Path:   path,
	}

	m.httpRequestsTotal[requestKey]++
	m.httpRequestCountByEP[durationKey]++
	m.httpRequestDurMS[durationKey] += uint64(duration.Milliseconds())
}

func (m *serviceMetrics) incClassifyOutcome(result string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.classifyOutcomesTotal[result]++
}

func (m *serviceMetrics) incClassifyError(code string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.classifyErrorsTotal[code]++
}

func (m *serviceMetrics) incClassifyRateLimited() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.classifyRateLimited++
}

func (m *serviceMetrics) metricsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write([]byte(m.renderPrometheus()))
}

func (m *serviceMetrics) renderPrometheus() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var builder strings.Builder

	builder.WriteString("# HELP hotdogcheck_http_requests_total Total HTTP requests by method/path/status.\n")
	builder.WriteString("# TYPE hotdogcheck_http_requests_total counter\n")
	requestKeys := make([]requestMetricKey, 0, len(m.httpRequestsTotal))
	for key := range m.httpRequestsTotal {
		requestKeys = append(requestKeys, key)
	}
	sort.Slice(requestKeys, func(i, j int) bool {
		if requestKeys[i].Path != requestKeys[j].Path {
			return requestKeys[i].Path < requestKeys[j].Path
		}
		if requestKeys[i].Method != requestKeys[j].Method {
			return requestKeys[i].Method < requestKeys[j].Method
		}
		return requestKeys[i].Status < requestKeys[j].Status
	})
	for _, key := range requestKeys {
		fmt.Fprintf(&builder, "hotdogcheck_http_requests_total{method=%q,path=%q,status=%q} %d\n",
			sanitizeMetricLabel(key.Method),
			sanitizeMetricLabel(key.Path),
			fmt.Sprintf("%d", key.Status),
			m.httpRequestsTotal[key],
		)
	}

	builder.WriteString("# HELP hotdogcheck_http_request_duration_ms_total Total HTTP request duration in milliseconds by method/path.\n")
	builder.WriteString("# TYPE hotdogcheck_http_request_duration_ms_total counter\n")
	durationKeys := make([]requestDurationKey, 0, len(m.httpRequestDurMS))
	for key := range m.httpRequestDurMS {
		durationKeys = append(durationKeys, key)
	}
	sort.Slice(durationKeys, func(i, j int) bool {
		if durationKeys[i].Path != durationKeys[j].Path {
			return durationKeys[i].Path < durationKeys[j].Path
		}
		return durationKeys[i].Method < durationKeys[j].Method
	})
	for _, key := range durationKeys {
		fmt.Fprintf(&builder, "hotdogcheck_http_request_duration_ms_total{method=%q,path=%q} %d\n",
			sanitizeMetricLabel(key.Method),
			sanitizeMetricLabel(key.Path),
			m.httpRequestDurMS[key],
		)
	}

	builder.WriteString("# HELP hotdogcheck_http_request_count_total Total HTTP request count by method/path.\n")
	builder.WriteString("# TYPE hotdogcheck_http_request_count_total counter\n")
	for _, key := range durationKeys {
		fmt.Fprintf(&builder, "hotdogcheck_http_request_count_total{method=%q,path=%q} %d\n",
			sanitizeMetricLabel(key.Method),
			sanitizeMetricLabel(key.Path),
			m.httpRequestCountByEP[key],
		)
	}

	builder.WriteString("# HELP hotdogcheck_classify_outcomes_total Total classify outcomes by result.\n")
	builder.WriteString("# TYPE hotdogcheck_classify_outcomes_total counter\n")
	outcomeKeys := sortedMapKeys(m.classifyOutcomesTotal)
	for _, result := range outcomeKeys {
		fmt.Fprintf(&builder, "hotdogcheck_classify_outcomes_total{result=%q} %d\n",
			sanitizeMetricLabel(result),
			m.classifyOutcomesTotal[result],
		)
	}

	builder.WriteString("# HELP hotdogcheck_classify_errors_total Total classify errors by error code.\n")
	builder.WriteString("# TYPE hotdogcheck_classify_errors_total counter\n")
	errorKeys := sortedMapKeys(m.classifyErrorsTotal)
	for _, code := range errorKeys {
		fmt.Fprintf(&builder, "hotdogcheck_classify_errors_total{code=%q} %d\n",
			sanitizeMetricLabel(code),
			m.classifyErrorsTotal[code],
		)
	}

	builder.WriteString("# HELP hotdogcheck_classify_rate_limited_total Total locally rate-limited classify requests.\n")
	builder.WriteString("# TYPE hotdogcheck_classify_rate_limited_total counter\n")
	fmt.Fprintf(&builder, "hotdogcheck_classify_rate_limited_total %d\n", m.classifyRateLimited)

	return builder.String()
}

func metricsMiddleware(metrics *serviceMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := &responseRecorder{ResponseWriter: w}
			next.ServeHTTP(recorder, r)

			if recorder.status == 0 {
				recorder.status = http.StatusOK
			}

			metrics.observeHTTPRequest(r.Method, r.URL.Path, recorder.status, time.Since(start))
		})
	}
}

func sortedMapKeys(values map[string]uint64) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sanitizeMetricLabel(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`)
	return replacer.Replace(value)
}
