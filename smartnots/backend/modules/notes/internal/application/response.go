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

// NoteResponse, bir notun dışa dönen hâli.
//
// UserID BURADA YOK: kimin olduğu istemciye söylenmez, zaten yalnız
// sahibine dönüyor. UpdatedAt de yok — listeyi sıralayan bir saklama
// detayı, istemcinin ona göre kod yazmasını istemiyoruz.
type NoteResponse struct {
	ID        string `json:"id"`
	TopicID   string `json:"topicId"`
	Title     string `json:"title"`
	SourceURL string `json:"sourceUrl"`

	// Body, BİÇİMLİ BELGE — düz dize değil. 06-zengin-metin ile gövde
	// kalın, renk, liste gibi biçimleri taşıyor ve bunlar metnin içine
	// gömülü işaretler olarak değil yapının kendisinde duruyor.
	Body   domain.Document `json:"body"`
	Status string          `json:"status"`
}

// NoteListResponse, not listesi.
//
// Dizi doğrudan değil bir nesnenin içinde dönüyor (ADR-0022).
type NoteListResponse struct {
	Notes []NoteResponse `json:"notes"`
}

// NoteCountResponse, bir konu başlığı ve statü çiftindeki not sayısı.
type NoteCountResponse struct {
	TopicID string `json:"topicId"`
	Status  string `json:"status"`
	Count   int    `json:"count"`
}

// NoteCountListResponse, bütün sayılar.
type NoteCountListResponse struct {
	Counts []NoteCountResponse `json:"counts"`
}

// ToNoteResponse, domain tipini yanıt tipine çevirir.
func ToNoteResponse(n domain.Note) NoteResponse {
	return NoteResponse{
		ID:        n.ID,
		TopicID:   n.TopicID,
		Title:     n.Title,
		SourceURL: n.SourceURL,
		Body:      n.Body,
		Status:    string(n.Status),
	}
}

// ToNoteListResponse, not dilimini yanıta çevirir.
//
// Boş girdi için boş DİLİM dönüyor, nil değil: nil JSON'da `null` olur ve
// istemcinin üzerinde döngü kurması hata verir.
func ToNoteListResponse(ns []domain.Note) *NoteListResponse {
	out := make([]NoteResponse, 0, len(ns))
	for _, n := range ns {
		out = append(out, ToNoteResponse(n))
	}
	return &NoteListResponse{Notes: out}
}

// ToNoteCountListResponse, sayıları yanıta çevirir.
func ToNoteCountListResponse(cs []NoteCount) *NoteCountListResponse {
	out := make([]NoteCountResponse, 0, len(cs))
	for _, c := range cs {
		out = append(out, NoteCountResponse{
			TopicID: c.TopicID,
			Status:  string(c.Status),
			Count:   c.Count,
		})
	}
	return &NoteCountListResponse{Counts: out}
}
