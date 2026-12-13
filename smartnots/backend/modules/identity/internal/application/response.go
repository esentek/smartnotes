// ROL:     INBOUND PORT
//          Command ve query handler'larının PAYLAŞTIĞI yanıt tipleri. Hangi
//          alanın istemciye gittiğini belirleyen tek yer (ADR-0004).
// KALIP:   Data Transfer Object

package application

import "time"

// UserResponse, istemciye dönen kullanıcı bilgisi.
//
// Şifre özütü burada YOK ve olmamalı: özüt istemciye gitmesi gereken bir şey
// değil, ve gittiği an kaba kuvvet saldırısı çevrimdışı yapılabilir hâle
// gelir (ADR-0027 kural 8).
type UserResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
}

// SessionResponse, giriş / kayıt / yenileme uçlarının yanıtı.
//
// JETON ALANLARI `json:"-"` TAŞIYOR. Bu bir anlaşma değil ENGEL: jenerik
// Serve yanıtı olduğu gibi serileştirdiği için etiket olmasa jeton gövdeye
// düşerdi. Jeton yalnız HttpOnly çerezle gidiyor; gövdeye girdiği an
// JavaScript onu okuyabilir hâle gelir ve çerezin bütün kazancı kaybolur
// (ADR-0027 kural 30, design → karar 6).
//
// Alanların struct'ta DURMASI gerekiyor çünkü çerezi yazan api/ katmanı
// jetonu handler'dan bu tip üzerinden alıyor.
type SessionResponse struct {
	AccessToken      string    `json:"-"`
	AccessExpiresAt  time.Time `json:"-"`
	RefreshToken     string    `json:"-"`
	RefreshExpiresAt time.Time `json:"-"`

	User UserResponse `json:"user"`
}

// VerificationResponse, kod gönderme ucunun yanıtı.
//
// Yanıt adresin kayıtlı olup olmadığına göre DEĞİŞMİYOR: hangi adresin
// kayıtlı olduğu bilgisi bu uçtan sızmaz (ADR-0027 kural 40).
type VerificationResponse struct {
	// DevCode YALNIZ geliştirme modunda doluyor; üretimde `omitempty`
	// sayesinde alan yanıta hiç girmiyor (ADR-0030).
	DevCode string `json:"devCode,omitempty"`
}

// OKResponse, gövdesinde taşınacak veri OLMAYAN işlemlerin yanıtı.
//
// BOŞ GÖVDE DÖNMÜYORUZ: `httpserver.Serve` jenerik bir yanıt tipi bekliyor
// ve istemci de "işlem oldu" bilgisini gövdeden okuyor. Şifre değişikliği
// gibi işlemlerden dönecek bir kaynak yok.
type OKResponse struct {
	OK bool `json:"ok"`
}
