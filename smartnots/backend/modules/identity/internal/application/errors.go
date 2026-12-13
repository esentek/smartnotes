// ROL:     INBOUND PORT
//          Modülün ürettiği hata kodlarının TEK listesi. Kod İngilizce
//          (makine okur), mesaj Türkçe (insan okur) — ADR-0014, ADR-0024.
// KALIP:   -

package application

import (
	"errors"

	"smartnots/pkg/apperr"
)

// TokenIssuer'ın döndürdüğü hatalar.
//
// İki durum AYRI tutuluyor: süresi geçmiş jeton sıradan bir sönme, geçersiz
// jeton ise ya bozulmuş ya uydurulmuş. İstemci yalnız birincisinde yenileme
// deniyor; ikisi karışsaydı bozuk bir jeton sonsuz yenileme denemesi
// doğururdu (design → karar 13).
var (
	ErrTokenExpired = errors.New("jetonun süresi dolmuş")
	ErrTokenInvalid = errors.New("jeton geçersiz")
)

// Giriş hataları.
//
// "e-posta kayıtlı değil" ile "şifre yanlış" AYNI hatayı döndürüyor. Ayrım
// yapılsaydı uç bir adres listesi doğrulama aracına dönerdi
// (ADR-0027 kural 12).
func ErrInvalidCredentials() *apperr.Error {
	return apperr.Unauthorized("auth.invalid_credentials",
		"e-posta ya da şifre hatalı")
}

// Oturum hataları.
func ErrNoSession() *apperr.Error {
	return apperr.Unauthorized("auth.no_session", "oturum açık değil")
}

// ErrSessionExpired, erişim jetonunun süresinin dolduğunu söyler.
//
// ErrNoSession'dan ayrı olması şart: istemci YALNIZ bu kodu görünce yenileme
// deniyor (design → karar 13).
func ErrSessionExpired() *apperr.Error {
	return apperr.Unauthorized("auth.session_expired",
		"oturumun süresi doldu")
}

func ErrRefreshInvalid() *apperr.Error {
	return apperr.Unauthorized("auth.refresh_invalid",
		"oturum yenilenemedi, yeniden giriş yapın")
}

// ErrRefreshReused, işaretli bir yenileme jetonunun ikinci kez geldiğini
// söyler. Bu durumda o hesabın BÜTÜN oturumları iptal ediliyor: masum bir
// açıklaması yok, jeton ya çalınmış ya kopyalanmış (ADR-0027 kural 34).
func ErrRefreshReused() *apperr.Error {
	return apperr.Unauthorized("auth.refresh_reused",
		"oturum güvenliği nedeniyle kapatıldı, yeniden giriş yapın")
}

// Kayıt hataları.
func ErrEmailTaken() *apperr.Error {
	return apperr.Conflict("auth.email_taken",
		"bu e-posta adresi zaten kayıtlı")
}

func ErrCodeInvalid() *apperr.Error {
	return apperr.Invalid("auth.code_invalid", "doğrulama kodu hatalı")
}

// ErrCodeExpired, kodun süresinin dolduğunu ya da deneme hakkının bittiğini
// söyler. İki durum TEK koda düşüyor çünkü kullanıcının yapacağı şey aynı:
// yeni kod istemek.
func ErrCodeExpired() *apperr.Error {
	return apperr.Invalid("auth.code_expired",
		"doğrulama kodunun süresi doldu, yeni kod isteyin")
}

func ErrRateLimited() *apperr.Error {
	return apperr.Invalid("auth.rate_limited",
		"çok fazla deneme yapıldı, biraz sonra tekrar deneyin")
}

// Biçim hataları.
func ErrInvalidEmail() *apperr.Error {
	return apperr.Invalid("user.invalid_email", "e-posta adresi geçersiz")
}

func ErrInvalidPassword() *apperr.Error {
	return apperr.Invalid("user.invalid_password",
		"şifre en az 10, en çok 72 karakter olmalı")
}

func ErrInvalidDisplayName() *apperr.Error {
	return apperr.Invalid("user.invalid_display_name",
		"kullanıcı ismi en az 2, en çok 50 karakter olmalı")
}

// ErrPasswordResetUnavailable, şifre sıfırlama bu kurulumda kapalı.
//
// Geliştirme gönderim kipinde kod SABİT, yani kimse adresin sahibi olduğunu
// kanıtlamıyor. Akış açık olsaydı herkes herkesin şifresini sıfırlayabilirdi
// (ADR-0030).
func ErrPasswordResetUnavailable() *apperr.Error {
	return apperr.Invalid("auth.password_reset_unavailable",
		"Şifre sıfırlama bu kurulumda kapalı: e-posta gönderimi açık değil.")
}

// ErrCurrentPasswordInvalid, verilen mevcut şifrenin yanlış olduğunu söyler.
//
// Girişten FARKLI olarak sebep açıkça söyleniyor: istek yapan kişinin oturumu
// zaten açık, yani hesabın var olduğunu bilen biri. Saklanacak bir şey yok ve
// "bir şeyler ters gitti" demek kullanıcıyı yanlış alanı düzeltmeye iter
// (ADR-0027 kural 12 burada konu dışı).
//
// 401 DEĞİL 400 ve bu bir detay değil, DAVRANIŞ farkı. İstemci her 401'i
// "oturum söndü" sayıyor: önce sessizce yenilemeyi deniyor, olmazsa
// kullanıcıyı giriş ekranına atıyor (api/client.js). O dal bilinçli ve
// yerinde — erişim çerezi söndüğünde sunucu "jeton yok" diyor, yani 401
// gerçekten oturum sönmesinin işareti.
//
// Bu hata ise oturumla ilgili DEĞİL: oturum açık ve geçerli, yanlış olan
// gövdedeki bir alan. 401 dönseydi kullanıcı mevcut şifresini bir kez yanlış
// yazdığında uygulamadan ATILIRDI. Bunu yazarken istemci testi yakaladı.
func ErrCurrentPasswordInvalid() *apperr.Error {
	return apperr.Invalid("auth.current_password_invalid",
		"mevcut şifreniz hatalı")
}
