// ROL:     INBOUND PORT
//          İsteği yapan kullanıcının kimliğini context'ten okuyan tek yer.
//          Her handler bunu çağırıyor (ADR-0012, ADR-0027 kural 4).
// KALIP:   -

package application

import (
	"context"

	"smartnots/pkg/authctx"
)

// UserIDFrom, context'teki kullanıcı kimliğini döner.
//
// Kimlik İSTEK TİPİNDEN DEĞİL context'ten okunuyor. İstek tipi istemciden
// geliyor; istemcinin verdiği bir kimliğe güvenilseydi herkes başkasının
// kimliğini yazıp onun defterini okuyabilirdi.
//
// Kimliği context'e koyan taraf identity modülünün middleware'i ve o
// kimliği jetondan okuyor.
//
// Kimlik yoksa hata dönüyor. Bu İKİNCİ savunma hattı: koruma tablosu
// (cmd/server/main.go) bu uçları zaten oturumsuz geçirmiyor, ama tablodan
// bir önek kaçarsa handler yine de veri döndürmüyor — boş kimlikle
// çalışan bir sorgu filtresiz çalışırdı (ADR-0027 kural 1).
func UserIDFrom(ctx context.Context) (string, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok {
		return "", ErrNoSession()
	}
	return userID, nil
}
