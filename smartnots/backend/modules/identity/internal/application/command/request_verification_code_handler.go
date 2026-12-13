// ROL:     INBOUND PORT
//          Bir e-posta adresi için doğrulama kodu üreten use case. Durum
//          değiştiriyor (doğrulama kaydı yazıyor), bu yüzden command/
//          altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// RequestVerificationCodeRequest, kod isteme isteği.
type RequestVerificationCodeRequest struct {
	Email string `json:"email"`
}

// RequestVerificationCodeHandler, adres için kod üretir ve göndericiye verir.
//
// HESAP AÇMIYOR. Hesap ikinci adımda, kod doğrulandıktan sonra açılıyor;
// böylece hiç doğrulanmamış adreslerden kullanıcı kaydı birikmiyor ve kimse
// başkasının adresini "rezerve" edemiyor (ADR-0027 kural 38).
type RequestVerificationCodeHandler struct {
	verifications application.VerificationRepository
	hasher        application.PasswordHasher
	sender        application.VerificationSender
	clock         application.Clock
	codeTTL       time.Duration
}

func NewRequestVerificationCodeHandler(
	verifications application.VerificationRepository,
	hasher application.PasswordHasher,
	sender application.VerificationSender,
	clock application.Clock,
	codeTTL time.Duration,
) *RequestVerificationCodeHandler {
	return &RequestVerificationCodeHandler{
		verifications: verifications,
		hasher:        hasher,
		sender:        sender,
		clock:         clock,
		codeTTL:       codeTTL,
	}
}

// Handle, kodu üretir, göndericiye verir ve ÖZÜTÜNÜ saklar.
//
// Yanıt adresin KAYITLI OLUP OLMADIĞINA GÖRE DEĞİŞMİYOR: kayıtlı bir adres
// için de kayıtsız bir adres için de aynı şey dönüyor. Ayrım yapılsaydı bu uç
// bir adres listesi doğrulama aracına dönerdi (ADR-0027 kural 40).
//
// Bu yüzden burada "kullanıcı var mı" diye HİÇ SORULMUYOR — sorulmadığı için
// yanıtın da ayrışma ihtimali yok.
//
// SIRA ÖNEMLİ: önce gönderici çağrılıyor, sonra özüt yazılıyor. Sebebi,
// geliştirme uyarlamasının kodu kendi sabit koduyla değiştirebilmesi;
// saklanan özüt kullanıcıya söylenen kodun özütü olmak ZORUNDA. Tersi
// olsaydı dev modda kullanıcıya "11111 gir" denip rastgele kodun özütü
// saklanırdı ve hiçbir kod kabul edilmezdi.
func (h *RequestVerificationCodeHandler) Handle(
	ctx context.Context, req *RequestVerificationCodeRequest,
) (*application.VerificationResponse, error) {
	email := domain.NormalizeEmail(req.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return nil, application.ErrInvalidEmail()
	}

	code, err := generateCode(domain.CodeDigits)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	effective, devCode, err := h.sender.Send(ctx, email, code)
	if err != nil {
		return nil, err
	}

	// Kod AÇIK saklanmıyor, özütü saklanıyor (ADR-0027 kural 36).
	//
	// bcrypt kullanılıyor, SHA-256 değil: kod yalnız bir milyon olasılıklı,
	// yani düşük entropili. Bcrypt'in yavaşlığı tam olarak düşük entropili
	// girdiyi korumak için var.
	hash, err := h.hasher.Hash(effective)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	now := h.clock.Now()

	// Upsert: aynı adrese ait önceki kayıt ÜZERİNE yazılıyor, yani bir adres
	// için yeni kod istendiğinde eskisi geçersiz oluyor (ADR-0030).
	if err := h.verifications.Upsert(ctx, domain.Verification{
		Email: email,

		// AMAÇ: bu uç yalnız KAYIT kodu veriyor. Şifre sıfırlama kodunun
		// kendi ucu var ve ikisi birbirinin yerine geçmiyor (ADR-0030).
		Purpose:   domain.PurposeRegister,
		CodeHash:  hash,
		Attempts:  0,
		ExpiresAt: now.Add(h.codeTTL),
		CreatedAt: now,
	}); err != nil {
		return nil, err
	}

	// devCode yalnız geliştirme modunda dolu; üretimde boş ve `omitempty`
	// sayesinde alan yanıta hiç girmiyor (ADR-0030).
	return &application.VerificationResponse{DevCode: devCode}, nil
}

// generateCode, n haneli rastgele bir kod üretir.
//
// crypto/rand kullanılıyor, math/rand DEĞİL (ADR-0027 kural 36): math/rand
// tahmin edilebilir bir diziden üretir ve saldırgan bir kodu gördüğünde
// sonrakileri hesaplayabilir.
//
// Modulo yanlılığı yok: 10 sayısı 256'yı tam bölmediği için 250'den büyük
// baytlar ATILIYOR. Atılmasaydı 0–5 arası haneler diğerlerinden biraz daha
// sık çıkardı ve kodun gerçek entropisi düşerdi.
func generateCode(n int) (string, error) {
	const digits = "0123456789"
	const threshold = 250 // 250 = 25 * 10; üstü atılıyor

	out := make([]byte, 0, n)
	buf := make([]byte, n)

	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("doğrulama kodu üretilemedi: %w", err)
		}
		for _, b := range buf {
			if b >= threshold {
				continue
			}
			out = append(out, digits[b%10])
			if len(out) == n {
				break
			}
		}
	}
	return string(out), nil
}
