package entity

import "time"

type Notification struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	Recipient string    `json:"recipient" bson:"recipient"`
	Subject   string    `json:"subject" bson:"subject"`
	Message   string    `json:"message" bson:"message"`
	Status    string    `json:"status" bson:"status"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}
