
package models

type Notification struct {
    ID        int    `json:"id"`
    Type      string `json:"type"`
    Message   string `json:"message"`
    Recipient string `json:"recipient"`
}
