// ROL:     INBOUND PORT
//          Testlerin oturum kaydını özütüyle bulabilmesi için yazılmış
//          yardımcı. Üretim kodundaki hashRefreshToken ile AYNI hesabı
//          yapıyor; ayrı yazılmasının sebebi o fonksiyonun dışa açık
//          olmaması.
// KALIP:   -

package command_test

import (
	"crypto/sha256"
	"encoding/hex"
)

func hashFor(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
