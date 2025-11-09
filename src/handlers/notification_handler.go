
package handlers

import (
    "notification-service/src/middlewares"
    "encoding/json"
    "net/http"
    "notification-service/src/models"
    "notification-service/src/services"
    "database/sql"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
    Name: "notification_requests_total",
    Help: "Total number of requests to notification service",
})

func init() {
    prometheus.MustRegister(requestCount)
}

func SetupRoutes(db *sql.DB) http.Handler {
    mux := http.NewServeMux()
    mux.Handle("/metrics", promhttp.Handler())
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    mux.HandleFunc("/notifications", func(w http.ResponseWriter, r *http.Request) {
        requestCount.Inc()
        switch r.Method {
        case http.MethodGet:
            notes, err := services.GetAllNotifications(db)
            if err != nil {
                http.Error(w, "Failed to fetch notifications", http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(notes)
        case http.MethodPost:
            var note models.Notification
            json.NewDecoder(r.Body).Decode(&note)
            err := services.CreateNotification(db, note)
            if err != nil {
                http.Error(w, "Failed to create notification", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
        }
    })
    return middlewares.AuthMiddleware(mux)
}
