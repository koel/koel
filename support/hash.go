package support

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
)

func SimpleHash(value string) string {
	sum := md5.Sum([]byte("koel-hash:" + value))

	return hex.EncodeToString(sum[:])
}

func CacheKey(parts ...string) string {
	return SimpleHash(strings.Join(parts, "."))
}
