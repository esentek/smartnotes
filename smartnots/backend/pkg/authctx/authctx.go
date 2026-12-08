// ROL:     OUTBOUND PORT
//          İsteği yapan kullanıcının kimliğini context üzerinde taşıyan tek
//          nokta. identity modülünün middleware'i koyar, bütün modüllerin
//          handler'ları okur (ADR-0004).
// KALIP:   -

// Bu paket neden pkg/ altında:
//
// Kimliği context'e koyan taraf identity/internal/api, okuyan taraf ise
// notes'un application katmanı olacak. Go'nun internal kuralı gereği notes,
// identity'nin internal/ ağacını import EDEMEZ. Bu yüzden anahtar ve iki
// yardımcı ortak bir yerde duruyor — iki modülün ortak olarak bildiği tek şey
// bu küçük paket.
//
// Paket bilerek küçük: üçüncü parti bir şey import etmiyor, fiber bilmiyor,
// yalnız context ve string taşıyor. Bu yüzden application katmanı onu import
// edebiliyor (ADR-0005).

package authctx

import "context"

// contextKey, context anahtarının tipi.
//
// Tip dışa açık DEĞİL ve string de değil: başka bir paket aynı adla bir
// anahtar tanımlayıp bu değeri kazara (ya da kasten) ezemesin diye. Go
// dokümantasyonunun önerdiği kalıp bu.
type contextKey struct{}

// userIDKey, kullanıcı kimliğinin context'teki anahtarı.
var userIDKey = contextKey{}

// WithUserID, kullanıcı kimliğini taşıyan yeni bir context döner.
//
// Yalnız identity modülünün middleware'i çağırır. Kimlik jetondan okunur;
// istemciden gelen bir alandan DEĞİL — istemcinin verdiği bir kimliğe
// güvenilmez (ADR-0027 kural 4).
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// UserID, context'teki kullanıcı kimliğini döner.
//
// İkinci dönüş değeri, kimliğin GERÇEKTEN konmuş olduğunu söyler. Boş dizge
// ile "hiç konmamış" durumunu ayırmıyoruz — ikisini aynı saymak, kimliksiz bir
// isteğin boş kimlikli bir kullanıcı gibi davranmasına yol açardı ve o
// kullanıcının sorguları filtresiz çalışırdı (ADR-0012).
//
// Değer yanlış tipteyse de false döner: tip doğrulaması sessizce atlanmaz.
func UserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	if !ok || id == "" {
		return "", false
	}
	return id, true
}
