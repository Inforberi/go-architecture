package redis

// Префиксы и TTL для ключей. Централизованно, чтобы не расползалось по коду.

const (
	KeyPrefixSession = "session:"
)

// KeySession возвращает ключ сессии по ID.
func KeySession(sessionID string) string {
	return KeyPrefixSession + sessionID
}

// SessionTTLSeconds возвращает TTL сессии в секундах (из конфига передаётся снаружи).
// В keyspace только нейминг; значение TTL задаётся при записи в session_store.
