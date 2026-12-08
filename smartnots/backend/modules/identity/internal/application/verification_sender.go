// ROL:     OUTBOUND PORT
//          Doğrulama kodunun kullanıcıya ulaştırılma sözleşmesi. Karşılayan
//          taraf infrastructure/verification_sender_dev.go ve
//          verification_sender_smtp.go (ADR-0030).
// KALIP:   Strategy (GoF, davranışsal)

package application

import "context"

// VerificationSender, doğrulama kodunu kullanıcıya ulaştırır.
//
// Arayüz olmasının sebebi: bu fazda gerçek e-posta gönderilmiyor ama
// gönderim noktası baştan belli olsun, sonradan araya girmek gerekmesin.
// Modu module.go seçiyor (ADR-0030).
type VerificationSender interface {
	// Send, kodu kullanıcıya ulaştırır.
	//
	// code, çağıranın crypto/rand ile ürettiği kod. Üretim uyarlaması onu
	// olduğu gibi gönderir.
	//
	// effective, KULLANICININ GİRECEĞİ koddur ve özütü bundan alınır.
	// Üretimde code ile aynıdır. Geliştirme uyarlaması bunu kendi sabit
	// koduyla DEĞİŞTİRİR: e-posta gitmediği için geliştiricinin her
	// seferinde log'a bakması istenmiyor. İki değerin ayrı olması şart —
	// saklanan özüt ile kullanıcıya söylenen kodun aynı şey olduğunun
	// güvencesi bu.
	//
	// devCode, kodun YANIT üzerinden bildirilip bildirilmeyeceğini söyler:
	// geliştirmede dolu, üretimde boş ve alan yanıta hiç girmiyor.
	Send(ctx context.Context, email, code string) (effective, devCode string, err error)
}
