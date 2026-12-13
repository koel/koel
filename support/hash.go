package support

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
	"time"
)

func SimpleHash(value string) string {
	sum := md5.Sum([]byte("koel-hash:" + value))

	return hex.EncodeToString(sum[:])
}

func CacheKey(parts ...string) string {
	return SimpleHash(strings.Join(parts, "."))
}

// Forever is how long a value PHP Koel would cache forever stays. MySQL and MariaDB store the expiry as a timestamp,
// which ends in 2038.
const Forever = 10 * 365 * 24 * time.Hour
