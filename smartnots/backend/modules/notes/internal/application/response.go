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

	// SectionID ve SectionTitle, eşleşmenin hangi sayfada olduğu
	// (ADR-0036). İkisi de `omitempty`: boşsa eşleşme notun kendi
	// gövdesinde ve istemci bölüm adı YAZMIYOR (`tag-index` spec'i).
	SectionID    string `json:"sectionId,omitempty"`
	SectionTitle string `json:"sectionTitle,omitempty"`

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
			NoteID:       m.NoteID,
			NoteTitle:    m.NoteTitle,
			SectionID:    m.SectionID,
			SectionTitle: m.SectionTitle,
			Annotation:   m.Annotation,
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

	// SectionID ve SectionTitle, eşleşmenin hangi sayfada geçtiği
	// (ADR-0036). İkisi de `omitempty`: boşsa eşleşme notun kendi
	// gövdesinde ve istemci bölüm adı YAZMIYOR (`note-search` spec'i).
	//
	// Boş dize yerine alanın hiç olmaması tercih edildi: istemcide
	// `if (hit.sectionTitle)` kontrolü boş dizeyle de çalışır ama
	// alanın yokluğu "bu birinci sayfa" bilgisini açıkça söylüyor.
	SectionID    string `json:"sectionId,omitempty"`
	SectionTitle string `json:"sectionTitle,omitempty"`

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
			SectionID:    h.SectionID,
			SectionTitle: h.SectionTitle,
			AnnotationID: h.AnnotationID,
			Snippet:      h.Snippet,
		})
	}
	return SearchResponse{Mode: mode, Query: query, Hits: out, Total: total}
}

// --- Bölüm (ADR-0036) ---

// SectionSummaryResponse, bölümün LİSTEDE dönen hâli — gövdesiz.
//
// AYRI BİR TİP ve bu bilinçli. Not tarafında ayrı özet tipi yazılmadı,
// çünkü fark tek alandı ve `omitempty` yetiyordu. Burada fark kararın
// kendisi: liste sorgusu gövdeyi ve açıklamaları veritabanından BİLE
// getirmiyor (10 design → karar 4). Tek tip kullanılsaydı yanıtta boş
// bir gövde görünür ve istemci onu "bölüm boş" sanabilirdi.
//
// NUMARA BURADA YOK. `order` sıfır tabanlı sıra; görünen "1." ya da
// "2.1" ondan hesaplanıyor ve saklanmıyor (ADR-0036 madde 6). Numarayı
// sunucu üretseydi istemci onu yeniden hesaplamak zorunda kalmazdı ama
// iki yerde iki ayrı numara doğma riski açılırdı.
type SectionSummaryResponse struct {
	ID     string `json:"id"`
	NoteID string `json:"noteId"`
	Order  int    `json:"order"`
	Title  string `json:"title"`

	// Tags, bu bölümün açıklamalarındaki etiket ADLARI — tekilleşmiş.
	//
	// GÖVDE GELMİYOR AMA ETİKET GELİYOR ve bu bir çelişki değil:
	// etiket rayı notun BÜTÜN sayfalarının etiketlerini gösteriyor ve
	// hangi sayfada bulunulduğundan bağımsız (`tag-index` spec'i).
	// Gelmezse ray her sayfa için bölüm başına bir istek atmak zorunda
	// kalırdı — on bölümlü notta on istek.
	//
	// Yalnız ADLAR geliyor, açıklamaların kendisi değil: rayın
	// ihtiyacı o kadar. Açıklamalar da gelse liste yanıtı gövdesiz
	// olmanın anlamını yitirirdi.
	Tags []string `json:"tags,omitempty"`
}

// SectionResponse, bölümün TEK OKUMADA dönen hâli — gövdeli.
type SectionResponse struct {
	ID     string `json:"id"`
	NoteID string `json:"noteId"`
	Order  int    `json:"order"`
	Title  string `json:"title"`

	// Body, BİÇİMLİ BELGE — notun gövdesiyle aynı tip ve aynı beyaz
	// listeden geçmiş (ADR-0032, ADR-0036 madde 5).
	Body domain.Document `json:"body"`

	// Annotations, bölümün açıklama iplikleri.
	//
	// Bölümün KENDİ kaydının içinde yaşıyorlar (10 design → karar 2).
	// `omitempty` ile açıklamasız bölümde alan hiç görünmüyor.
	Annotations []domain.Annotation `json:"annotations,omitempty"`
}

// SectionListResponse, notun bölüm listesi.
type SectionListResponse struct {
	Sections []SectionSummaryResponse `json:"sections"`
}

// ToSectionResponse, domain tipini gövdeli yanıta çevirir.
func ToSectionResponse(s domain.Section) SectionResponse {
	return SectionResponse{
		ID:          s.ID,
		NoteID:      s.NoteID,
		Order:       s.Order,
		Title:       s.Title,
		Body:        s.Body,
		Annotations: s.Annotations,
	}
}

// ToSectionListResponse, bölüm dilimini liste yanıtına çevirir.
//
// Boş girdi için boş DİLİM dönüyor, nil değil: nil JSON'da `null` olur
// ve istemcinin üzerinde döngü kurması hata verir. Bölümsüz not tek
// sayfalı bir nottur, hata değil.
func ToSectionListResponse(ss []domain.Section) *SectionListResponse {
	out := make([]SectionSummaryResponse, 0, len(ss))
	for _, s := range ss {
		out = append(out, SectionSummaryResponse{
			ID:     s.ID,
			NoteID: s.NoteID,
			Order:  s.Order,
			Title:  s.Title,
			Tags:   sectionTags(s),
		})
	}
	return &SectionListResponse{Sections: out}
}

// sectionTags, bölümün açıklamalarındaki etiket adlarını tekilleştirip
// döner.
//
// SIRA KORUNUYOR (ilk görülen önce), alfabetik değil: ray adları
// sunucudan gelen `/tags` listesine göre sıralıyor ve buradaki sıra
// yalnız hangi adların var olduğunu söylüyor. Alfabetik sıralamak
// yanıltıcı bir anlam katardı.
func sectionTags(s domain.Section) []string {
	seen := map[string]bool{}
	out := []string{}

	for _, a := range s.Annotations {
		for _, e := range a.Tags {
			if seen[e] {
				continue
			}
			seen[e] = true
			out = append(out, e)
		}
	}

	// BOŞSA nil dönüyor: `omitempty` ile alan hiç yazılmıyor ve
	// etiketsiz bölümün yanıtı gereksiz bir boş dizi taşımıyor.
	if len(out) == 0 {
		return nil
	}
	return out
}

// SectionReferrerResponse, bir bölüme referans veren sayfa.
type SectionReferrerResponse struct {
	// SectionID boşsa referans notun kendi gövdesinde, yani birinci
	// sayfada (ADR-0036 madde 2).
	SectionID string `json:"sectionId,omitempty"`

	Title string `json:"title"`
	Count int    `json:"count"`
}

// SectionReferrerListResponse, bir bölüme bağlanan sayfaların listesi.
type SectionReferrerListResponse struct {
	Referrers []SectionReferrerResponse `json:"referrers"`
}

// ToSectionReferrerListResponse, domain tipini yanıta çevirir.
//
// Boş girdi için boş DİLİM dönüyor, nil değil: nil JSON'da `null` olur
// ve istemcinin üzerinde döngü kurması hata verir.
func ToSectionReferrerListResponse(
	in []SectionReferrer,
) *SectionReferrerListResponse {
	out := make([]SectionReferrerResponse, 0, len(in))
	for _, r := range in {
		out = append(out, SectionReferrerResponse{
			SectionID: r.SectionID,
			Title:     r.Title,
			Count:     r.Count,
		})
	}
	return &SectionReferrerListResponse{Referrers: out}
}

// DeskSummaryResponse, defter özetinin yanıtı.
//
// Dört sayı DÜZ alanlar, bir liste değil: sayıların adları sabit ve
// istemci dördünü de adıyla okuyor. Liste olsaydı istemci sıraya ya da
// anahtar aramasına bağlanırdı.
type DeskSummaryResponse struct {
	Notes       int `json:"notes"`
	Topics      int `json:"topics"`
	Annotations int `json:"annotations"`
	Tags        int `json:"tags"`
}

// ToDeskSummaryResponse, özeti yanıta çevirir.
func ToDeskSummaryResponse(s DeskSummary) *DeskSummaryResponse {
	return &DeskSummaryResponse{
		Notes:       s.Notes,
		Topics:      s.Topics,
		Annotations: s.Annotations,
		Tags:        s.Tags,
	}
}
