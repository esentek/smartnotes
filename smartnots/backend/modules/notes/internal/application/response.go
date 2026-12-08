// ROL:     INBOUND PORT
//          Command ve query handler'larının paylaştığı yanıt tipleri
//          (ADR-0004). Dışa dönen biçim burada tanımlı.
// KALIP:   DTO (PoEAA)

package application

import "smartnots/modules/notes/internal/domain"

// TopicResponse, bir konu başlığının dışa dönen hâli.
//
// ATA ZİNCİRİ (Path) BURADA YOK ve bu bilinçli. Zincir bir saklama
// detayı: alt ağaç sorgusunun tek sorguda çalışmasını sağlıyor, istemciye
// hiçbir şey anlatmıyor. İstemci ağacı ParentID'den kuruyor
// (design → karar 9).
//
// Sızdırılsaydı istemci ona göre kod yazmaya başlar ve saklama biçimini
// değiştirmek istemciyi de kırardı.
type TopicResponse struct {
	ID       string `json:"id"`
	ParentID string `json:"parentId"`
	Name     string `json:"name"`
}

// TopicListResponse, konu başlığı listesi.
//
// Dizi doğrudan değil bir nesnenin içinde dönüyor: yanıtın köküne dizi
// koymak, sonradan alan eklenmesini imkânsız kılar (ADR-0022).
type TopicListResponse struct {
	Topics []TopicResponse `json:"topics"`
}

// ReadingStatusResponse, bir okuma statüsünün dışa dönen hâli.
type ReadingStatusResponse struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ReadingStatusListResponse, dört statü.
type ReadingStatusListResponse struct {
	Statuses []ReadingStatusResponse `json:"statuses"`
}

// ToTopicResponse, domain tipini yanıt tipine çevirir.
func ToTopicResponse(h domain.Topic) TopicResponse {
	return TopicResponse{
		ID:       h.ID,
		ParentID: h.ParentID,
		Name:     h.Name,
	}
}

// ToTopicListResponse, konu başlığı dilimini yanıta çevirir.
//
// Boş girdi için boş DİLİM dönüyor, nil değil: nil bir dilim JSON'da `null`
// olarak yazılır ve istemcinin üzerinde döngü kurması hata verir. Boş dilim
// `[]` olarak yazılıyor.
func ToTopicListResponse(hs []domain.Topic) *TopicListResponse {
	out := make([]TopicResponse, 0, len(hs))
	for _, h := range hs {
		out = append(out, ToTopicResponse(h))
	}
	return &TopicListResponse{Topics: out}
}

// ToReadingStatusListResponse, dört statüyü yanıta çevirir.
func ToReadingStatusListResponse(
	infos []domain.ReadingStatusInfo,
) *ReadingStatusListResponse {
	out := make([]ReadingStatusResponse, 0, len(infos))
	for _, info := range infos {
		out = append(out, ReadingStatusResponse{
			Value: string(info.Value),
			Label: info.Label,
		})
	}
	return &ReadingStatusListResponse{Statuses: out}
}
