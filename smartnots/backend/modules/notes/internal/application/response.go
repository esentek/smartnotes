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
	ID      string `json:"id"`
	TopicID string `json:"topicId"`
	Title   string `json:"title"`
	// Sources, notun kaynakları.
	//
	// Tek alanlı `sourceUrl` KALKTI (07 design → karar 18). Eski
	// kayıtlar okunurken listeye çevriliyor, yani istemci her zaman
	// liste görüyor.
	Sources []domain.Source `json:"sources"`

	// Body, BİÇİMLİ BELGE — düz dize değil. 06-zengin-metin ile gövde
	// kalın, renk, liste gibi biçimleri taşıyor ve bunlar metnin içine
	// gömülü işaretler olarak değil yapının kendisinde duruyor.
	Body   domain.Document `json:"body"`
	Status string          `json:"status"`

	// Annotations, notun açıklama iplikleri.
	//
	// LİSTEDE BOŞ, tek not okumasında dolu. Liste bir özet: yirmi notlu
	// bir statüde her notun bütün iplikleri gönderilseydi liste
	// yüklemesi notun kendisinden ağır olurdu. Ayrı bir özet tipi
	// yazılmadı çünkü fark tek alan; `omitempty` ile liste yanıtında
	// alan hiç görünmüyor.
	Annotations []domain.Annotation `json:"annotations,omitempty"`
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
		ID:          n.ID,
		TopicID:     n.TopicID,
		Title:       n.Title,
		Sources:     n.Sources,
		Body:        n.Body,
		Status:      string(n.Status),
		Annotations: n.Annotations,
	}
}

// ToNoteListResponse, not dilimini yanıta çevirir.
//
// Boş girdi için boş DİLİM dönüyor, nil değil: nil JSON'da `null` olur ve
// istemcinin üzerinde döngü kurması hata verir.
func ToNoteListResponse(ns []domain.Note) *NoteListResponse {
	out := make([]NoteResponse, 0, len(ns))
	for _, n := range ns {
		r := ToNoteResponse(n)

		// Açıklamalar LİSTEDEN düşüyor. Liste bir özet; iplikler
		// notun kendisi açıldığında geliyor.
		r.Annotations = nil

		out = append(out, r)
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

// ---- Etiket (08) ----

// TagResponse, bir etiket ve eşleşme sayısı.
type TagResponse struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// TagListResponse, etiket listesi.
//
// Dizi doğrudan değil bir nesnenin içinde dönüyor (ADR-0022).
type TagListResponse struct {
	Tags []TagResponse `json:"tags"`
}

// ToTagListResponse, domain tipini yanıt tipine çevirir.
func ToTagListResponse(in []TagCount) TagListResponse {
	out := make([]TagResponse, 0, len(in))
	for _, t := range in {
		out = append(out, TagResponse{Tag: t.Tag, Count: t.Count})
	}
	return TagListResponse{Tags: out}
}

// TagMatchResponse, bir etiketin tek eşleşmesi.
//
// Kaynak notun ADI DA var: sonuç görünümü her eşleşmenin hangi nottan
// geldiğini yazıyor.
type TagMatchResponse struct {
	NoteID    string `json:"noteId"`
	NoteTitle string `json:"noteTitle"`

	Annotation domain.Annotation `json:"annotation"`
}

// TagMatchListResponse, bir etiketin bütün eşleşmeleri.
//
// Etiketin ADI da dönüyor: istemci adresten okuduğu adı değil,
// normalleşmiş hâlini gösteriyor.
type TagMatchListResponse struct {
	Tag     string             `json:"tag"`
	Matches []TagMatchResponse `json:"matches"`
}

// ToTagMatchListResponse, domain tipini yanıt tipine çevirir.
func ToTagMatchListResponse(tag string, in []TagMatch) TagMatchListResponse {
	out := make([]TagMatchResponse, 0, len(in))
	for _, m := range in {
		out = append(out, TagMatchResponse{
			NoteID:     m.NoteID,
			NoteTitle:  m.NoteTitle,
			Annotation: m.Annotation,
		})
	}
	return TagMatchListResponse{Tag: tag, Matches: out}
}

// SearchHitResponse, bir arama eşleşmesinin yanıttaki hâli.
//
// Eşleşen söz VURGULANMIŞ GELMİYOR: parça düz metin. Vurgu istemcide,
// metni parçalayıp ayrı düğümler olarak çizilerek yapılıyor — sunucudan
// işaretlenmiş metin göndermek `innerHTML` yolunu açardı ve o yasak
// (ADR-0021, 09 design → karar 5).
type SearchHitResponse struct {
	NoteID    string `json:"noteId"`
	NoteTitle string `json:"noteTitle"`
	TopicName string `json:"topicName"`

	// AnnotationID yalnız açıklama aramasında dolu.
	AnnotationID string `json:"annotationId,omitempty"`

	Snippet string `json:"snippet"`
}

// SearchResponse, bir aramanın sonucu.
//
// `total` ile `hits` uzunluğu AYRI şeyler: liste en çok limit kadar
// satır taşıyor, `total` ise var olan eşleşme sayısı. "Yirmi sonucun
// tümünü gör" yazısı bu farka dayanıyor.
//
// Aranan söz ve kapsam da dönüyor: istemci yanıtı aldığında kutuda
// başka bir şey yazıyor olabilir ve sonucu yanlış sorguya
// yakıştırmaması gerekiyor.
type SearchResponse struct {
	Mode  string `json:"mode"`
	Query string `json:"query"`

	Hits  []SearchHitResponse `json:"hits"`
	Total int                 `json:"total"`
}

// ToSearchResponse, domain tipini yanıt tipine çevirir.
func ToSearchResponse(
	mode, query string, in []SearchHit, total int,
) SearchResponse {
	out := make([]SearchHitResponse, 0, len(in))
	for _, h := range in {
		out = append(out, SearchHitResponse{
			NoteID:       h.NoteID,
			NoteTitle:    h.NoteTitle,
			TopicName:    h.TopicName,
			AnnotationID: h.AnnotationID,
			Snippet:      h.Snippet,
		})
	}
	return SearchResponse{Mode: mode, Query: query, Hits: out, Total: total}
}
