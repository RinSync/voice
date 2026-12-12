package rooms

import "time"

type Grant struct {
 Subject string
 Room string
 Audience string
 ExpiresAt time.Time
}

// Allows is a claim check only. Call after cryptographic verification.
func (g Grant) Allows(subject, room, audience string, now time.Time) bool {
 return subject != "" && room != "" && audience != "" && g.Subject == subject && g.Room == room && g.Audience == audience && now.Before(g.ExpiresAt)
}
