
package services

import (
    "database/sql"
    "notification-service/src/models"
)

func CreateNotification(db *sql.DB, note models.Notification) error {
    _, err := db.Exec("INSERT INTO notifications (type, message, recipient) VALUES ($1, $2, $3)", note.Type, note.Message, note.Recipient)
    return err
}

func GetAllNotifications(db *sql.DB) ([]models.Notification, error) {
    rows, err := db.Query("SELECT id, type, message, recipient FROM notifications")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var notes []models.Notification
    for rows.Next() {
        var note models.Notification
        rows.Scan(&note.ID, &note.Type, &note.Message, &note.Recipient)
        notes = append(notes, note)
    }
    return notes, nil
}
