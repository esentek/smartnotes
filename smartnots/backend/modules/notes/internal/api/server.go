// ROL:     DRIVING ADAPTER
//          Modülün rota tablosu. Her uç pkg/httpserver.Serve ile bağlanıyor;
//          tekrar eden controller kodu yok (ADR-0007, ADR-0022).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/pkg/httpserver"
)

// Commands, durum değiştiren use case'ler.
type Commands struct {
	CreateTopic *command.CreateTopicHandler
	RenameTopic *command.RenameTopicHandler
	MoveTopic   *command.MoveTopicHandler
	DeleteTopic *command.DeleteTopicHandler

	CreateNote    *command.CreateNoteHandler
	RenameNote    *command.RenameNoteHandler
	UpdateBody    *command.UpdateBodyHandler
	AddSource     *command.AddSourceHandler
	RemoveSource  *command.RemoveSourceHandler
	SetNoteStatus *command.SetNoteStatusHandler
	MoveNote      *command.MoveNoteHandler
	DeleteNote    *command.DeleteNoteHandler

	UploadImage *command.UploadImageHandler

	AddAnnotation *command.AddAnnotationHandler
	AddTurn       *command.AddTurnHandler
	UpdateTurn    *command.UpdateTurnHandler
	DeleteTurn    *command.DeleteTurnHandler

	AddTag    *command.AddTagHandler
	RemoveTag *command.RemoveTagHandler

	// Dil notu uçları. Silme AYRI DEĞİL: dil notu da bir halka, var
	// olan `DeleteTurn` onu siliyor.
	SetForm       *command.SetFormHandler
	SetFormLayout *command.SetFormLayoutHandler
	SetPartOrder  *command.SetPartOrderHandler

	// Bölümün açıklama uçları. Not tarafının AYNISI, tek fark adresin
	// bölüm kimliğini de taşıması (`note-sections` spec'i).
	AddSectionAnnotation *command.AddSectionAnnotationHandler
	AddSectionTurn       *command.AddSectionTurnHandler
	UpdateSectionTurn    *command.UpdateSectionTurnHandler
	DeleteSectionTurn    *command.DeleteSectionTurnHandler
	AddSectionTag        *command.AddSectionTagHandler
	RemoveSectionTag     *command.RemoveSectionTagHandler

	SetSectionForm       *command.SetSectionFormHandler
	SetSectionFormLayout *command.SetSectionFormLayoutHandler
	SetSectionPartOrder  *command.SetSectionPartOrderHandler

	// Bölüm uçları (ADR-0036).
	CreateSection     *command.CreateSectionHandler
	RenameSection     *command.RenameSectionHandler
	UpdateSectionBody *command.UpdateSectionBodyHandler
	ReorderSection    *command.ReorderSectionHandler
	DeleteSection     *command.DeleteSectionHandler
}

// Queries, yalnız okuyan use case'ler.
type Queries struct {
	ListTopics          *query.ListTopicsHandler
	GetSubtree          *query.GetSubtreeHandler
	ListReadingStatuses *query.ListReadingStatusesHandler

	ListNotes      *query.ListNotesHandler
	GetNote        *query.GetNoteHandler
	CountNotes     *query.CountNotesHandler
	GetDeskSummary *query.GetDeskSummaryHandler
	GetFile        *query.GetFileHandler

	ListTags *query.ListTagsHandler
	GetTag   *query.GetTagHandler

	SearchNotes *query.SearchNotesHandler

	// Bölüm okumaları İKİ UÇ: liste gövdesiz, tek bölüm gövdeli
	// (10 design → karar 4).
	ListSections *query.ListSectionsHandler
	GetSection   *query.GetSectionHandler

	// Bir bölüme kimlerin bağlandığı. AYRI UÇ: silme onayı açılırken
	// çağrılıyor ve gövdeleri okumayı gerektiriyor.
	ListSectionReferrers *query.ListSectionReferrersHandler
}

// Handlers, modülün bütün use case'leri. module.go dolduruyor (ADR-0026).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

// Options, rota tablosunun ihtiyaç duyduğu ayarlar.
type Options struct {
	Handlers       Handlers
	RequestTimeout time.Duration
}

// Register, modülün rotalarını verilen gruba kaydeder.
//
// Grup /api/v1 köküne bağlı (ADR-0022). Oturum KORUMASI burada DEĞİL,
// main.go'daki tabloda: yeni bir korunan önek eklenince korumanın da aynı
// yerde görünmesi için.
//
// Yeniden adlandırma ve taşıma AYRI uçlar. Tek bir PATCH /topics/:id
// ikisini de yapabilirdi, ama o zaman handler gelen alanlara bakıp hangi
// işi yapacağına karar ederdi ve iki farklı kural kümesi (ad tekilliği ·
// döngü + derinlik) tek yere girerdi. ADR-0022: uç başına tek iş.
//
// Kullanıcı kimliğini okuyan bir kabuk YOK: kimliği handler'ın kendisi
// context'ten alıyor, dolayısıyla Serve doğrudan kullanılıyor.
func Register(r fiber.Router, opts Options) {
	t := opts.RequestTimeout
	c := opts.Handlers.Commands
	q := opts.Handlers.Queries

	topics := r.Group("/topics")

	topics.Get("",
		httpserver.Serve(q.ListTopics, fiber.StatusOK, t))

	// 201: yeni bir kaynak doğuyor ve yanıt onun kimliğini taşıyor.
	topics.Post("",
		httpserver.Serve(c.CreateTopic, fiber.StatusCreated, t))

	// Alt ağaç ayrı bir uç, sorgu parametresi değil: "bu konu başlığı ve
	// altındakiler" ürünün ana kapsamı ve adreste görünmesi doğru.
	topics.Get("/:id/subtree",
		httpserver.Serve(q.GetSubtree, fiber.StatusOK, t))

	topics.Patch("/:id/name",
		httpserver.Serve(c.RenameTopic, fiber.StatusOK, t))

	topics.Patch("/:id/parent",
		httpserver.Serve(c.MoveTopic, fiber.StatusOK, t))

	// 204: silmenin döndürecek bir kaynağı yok.
	topics.Delete("/:id",
		httpserver.Serve(c.DeleteTopic, fiber.StatusNoContent, t))

	// Bir başlığın belirli statüdeki notları. /topics altında, çünkü soru
	// "bu başlığın notları" — kaynak başlığa bağlı. Statü sorgu
	// parametresinden geliyor: statü notun bir alanı, ayrı bir kaynak değil.
	topics.Get("/:id/notes",
		httpserver.Serve(q.ListNotes, fiber.StatusOK, t))

	notes := r.Group("/notes")

	// SIRA ÖNEMLİ: /notes/counts, /notes/:id'den ÖNCE kayıtlı. Fiber
	// rotaları kayıt sırasına göre eşliyor; sonra kaydedilseydi "counts"
	// bir not kimliği sanılır ve sayı ucu hiç çalışmazdı.
	notes.Get("/counts",
		httpserver.Serve(q.CountNotes, fiber.StatusOK, t))

	// ÖZET DE /:id'DEN ÖNCE, /counts ve /search ile aynı sebeple:
	// sonra kaydedilseydi "summary" bir not kimliği sanılır ve uç 404
	// dönerdi. Nöbetçisi server_test.go içindeki sıra testi.
	//
	// /notes ALTINDA çünkü saydığı şey defterin içeriği. Hesap sayfası
	// bunu çağırıyor ama sayılar hesaba değil DEFTERE ait.
	notes.Get("/summary",
		httpserver.Serve(q.GetDeskSummary, fiber.StatusOK, t))

	// ARAMA DA /:id'DEN ÖNCE ve aynı sebeple. İlk yazımda en sona
	// konmuştu: `/notes/search` adresi `/notes/:id` rotasına takıldı,
	// "search" bir not kimliği sanıldı ve uç 404 döndü. Birim testleri
	// bunu yakalamadı — handler doğru çalışıyordu, ona hiç
	// gelinmiyordu. Uçtan uca kontrol yakaladı; nöbetçisi artık
	// server_test.go içindeki sıra testi.
	//
	// /notes ALTINDA olması bilinçli: aradığı şey notlar — notun adı,
	// gövdesi ve açıklamaları. Etiket araması buraya girmiyor, var olan
	// /tags ucunu kullanıyor (09 design → karar 6).
	//
	// Söz ve kapsam SORGU DİZİSİNDE, yolda değil: aranan söz serbest
	// metin ve yolda taşınması adresi kaçışlı karakterlerle
	// doldururdu.
	notes.Get("/search",
		httpserver.Serve(q.SearchNotes, fiber.StatusOK, t))

	// 201: yeni bir kaynak doğuyor ve yanıt onun kimliğini taşıyor.
	notes.Post("",
		httpserver.Serve(c.CreateNote, fiber.StatusCreated, t))

	notes.Get("/:id",
		httpserver.Serve(q.GetNote, fiber.StatusOK, t))

	// Ad, gövde, statü ve başlık AYRI uçlar. Tek bir PATCH /notes/:id
	// dördünü de yapabilirdi ama o zaman handler her istekte hangi alanın
	// geldiğine bakıp karar verirdi ve dört ayrı kural kümesi tek yere
	// girerdi (ADR-0022: uç başına tek iş).
	notes.Patch("/:id/title",
		httpserver.Serve(c.RenameNote, fiber.StatusOK, t))

	notes.Patch("/:id/body",
		httpserver.Serve(c.UpdateBody, fiber.StatusOK, t))

	// KAYNAKLAR BİR LİSTE, tek alan değil (07 design → karar 18).
	//
	// Eski `PATCH /:id/source` ucu KALKTI: tek bir adresi değiştiren
	// bir uç, listeye eklemeyi ve listeden çıkarmayı anlatamıyor.
	//
	// Ekleme notun tamamını döndürüyor çünkü kimliği sunucu üretiyor
	// ve istemci listeyi yeniden çiziyor.
	notes.Post("/:id/sources",
		httpserver.Serve(c.AddSource, fiber.StatusCreated, t))

	// 200, 204 DEĞİL: silindikten sonra kalan liste dönüyor.
	notes.Delete("/:id/sources/:sourceId",
		httpserver.Serve(c.RemoveSource, fiber.StatusOK, t))

	notes.Patch("/:id/status",
		httpserver.Serve(c.SetNoteStatus, fiber.StatusOK, t))

	notes.Patch("/:id/topic",
		httpserver.Serve(c.MoveNote, fiber.StatusOK, t))

	// 204: silmenin döndürecek bir kaynağı yok.
	notes.Delete("/:id",
		httpserver.Serve(c.DeleteNote, fiber.StatusNoContent, t))

	// AÇIKLAMA UÇLARI.
	//
	// Hepsi /notes altında ve bu bilinçli: açıklama notun dokümanının
	// içinde yaşıyor (ADR-0011), yani notundan bağımsız bir kaynak
	// değil. Kendi köküne (/annotations/:id) konsaydı adres notun
	// kimliğini taşımaz ve sahiplik her sorguda notu ayrıca aramayı
	// gerektirirdi.
	//
	// AÇIKLAMA SİLME UCU YOK. İstemci gövdeden işareti kaldırıyor,
	// gövde kaydı da karşılığı olmayan ipliği düşürüyor
	// (07 design → karar 13). Ayrı bir uç iki yere dokunurdu ve bu
	// projede transaction yok.
	notes.Post("/:id/annotations",
		httpserver.Serve(c.AddAnnotation, fiber.StatusCreated, t))

	notes.Post("/:id/annotations/:annotationId/turns",
		httpserver.Serve(c.AddTurn, fiber.StatusCreated, t))

	notes.Patch("/:id/annotations/:annotationId/turns/:turnId",
		httpserver.Serve(c.UpdateTurn, fiber.StatusOK, t))

	// 200, 204 DEĞİL: halka silindikten sonra ipliğin kalan hâli
	// dönüyor ve istemci onu çiziyor. Not silmede 204 olmasının sebebi
	// orada dönecek bir kaynağın kalmaması.
	notes.Delete("/:id/annotations/:annotationId/turns/:turnId",
		httpserver.Serve(c.DeleteTurn, fiber.StatusOK, t))

	// DİL NOTU UÇLARI.
	//
	// PUT, POST DEĞİL: bir açıklamada en fazla BİR dil notu bulunuyor,
	// yani uç bir koleksiyona ekleme yapmıyor, tek bir kaynağı yazıyor.
	// İkinci yapıştırma var olanı tazeliyor; POST olsaydı adres her
	// çağrıda yeni bir kaynak doğuruyormuş gibi okunurdu.
	notes.Put("/:id/annotations/:annotationId/form",
		httpserver.Serve(c.SetForm, fiber.StatusOK, t))

	// Formun düzeni: alan sırası ve kayıt grupları BİRLİKTE. İkisi de
	// aynı işin iki yüzü — "formun düzeni" (ADR-0022'nin "uç başına tek
	// iş" kuralı bu işi tek sayıyor). Ayrı uçlar olsaydı birini yazan
	// istek diğerini okumadan göndermek zorunda kalırdı.
	notes.Put("/:id/annotations/:annotationId/turns/:turnId/layout",
		httpserver.Serve(c.SetFormLayout, fiber.StatusOK, t))

	// İpliğin parça sırası: Etiketler · Açıklamalar · Dil notu.
	notes.Put("/:id/annotations/:annotationId/part-order",
		httpserver.Serve(c.SetPartOrder, fiber.StatusOK, t))

	// BÖLÜM UÇLARI (ADR-0036).
	//
	// Hepsi /notes altında, `/sections/:id` gibi kendi kökünde DEĞİL.
	// Bölüm ayrı koleksiyonda duruyor (10 design → karar 1) ama notun
	// dışında yaşamıyor: adres notun kimliğini taşımasa sahiplik her
	// sorguda notu ayrıca aramayı gerektirirdi ve bölüm kimliği tek
	// başına yeterli görünürdü — ADR-0012'nin en sık ihlal edildiği
	// yer tam bu.
	//
	// Kalıp `/:id/sources` ve `/:id/annotations` ile aynı.
	//
	// LİSTE GÖVDESİZ, TEK BÖLÜM GÖVDELİ ve bu iki ayrı uç. Tek uç
	// olsaydı ya liste bütün gövdeleri taşırdı (on bölümlü notta tek
	// sayfayı çizmek on gövdeyi okumak), ya da sayfa gövdesiz gelirdi.
	notes.Get("/:id/sections",
		httpserver.Serve(q.ListSections, fiber.StatusOK, t))

	notes.Get("/:id/sections/:sectionId",
		httpserver.Serve(q.GetSection, fiber.StatusOK, t))

	// Silme onayı bu uca soruyor: "bu bölüme nereden bağlanılmış".
	// Silme sırasında o bağlar sökülüyor, yani kullanıcı neyin
	// değişeceğini ÖNCEDEN görüyor.
	notes.Get("/:id/sections/:sectionId/referrers",
		httpserver.Serve(q.ListSectionReferrers, fiber.StatusOK, t))

	// 201: yeni bir kaynak doğuyor ve yanıt onun kimliğini VE sırasını
	// taşıyor. Sırayı sunucu veriyor, istemci göndermiyor.
	notes.Post("/:id/sections",
		httpserver.Serve(c.CreateSection, fiber.StatusCreated, t))

	// Ad, gövde ve sıra AYRI uçlar — notun ad/gövde/statü ayrımıyla
	// aynı gerekçe (ADR-0022: uç başına tek iş).
	notes.Patch("/:id/sections/:sectionId/title",
		httpserver.Serve(c.RenameSection, fiber.StatusOK, t))

	notes.Patch("/:id/sections/:sectionId/body",
		httpserver.Serve(c.UpdateSectionBody, fiber.StatusOK, t))

	// 200 ve BÜTÜN LİSTE dönüyor: taşıma aradaki bütün bölümlerin
	// sırasını değiştiriyor, tek kayıt dönseydi istemci diğerlerinin
	// sırasını eski bilirdi.
	notes.Patch("/:id/sections/:sectionId/order",
		httpserver.Serve(c.ReorderSection, fiber.StatusOK, t))

	// 204: silmenin döndürecek bir kaynağı yok. Kaynak silmede 200
	// dönüyordu çünkü orada kalan LİSTE anlamlıydı; burada liste
	// istemcide zaten güncelleniyor ve sıra numarası hesaplanıyor.
	notes.Delete("/:id/sections/:sectionId",
		httpserver.Serve(c.DeleteSection, fiber.StatusNoContent, t))

	// BÖLÜMÜN AÇIKLAMA UÇLARI.
	//
	// Adres not tarafının AYNISI, arada bir `sections/:sectionId` daha
	// var. Açıklama bölümün kaydının içinde yaşıyor (10 design →
	// karar 2), yani bölümünden bağımsız bir kaynak değil — kendi
	// köküne konsaydı sahiplik her sorguda bölümü ayrıca aramayı
	// gerektirirdi.
	//
	// AÇIKLAMA SİLME UCU YOK, not tarafıyla aynı sebeple: istemci
	// gövdeden işareti kaldırıyor, gövde kaydı da karşılığı olmayan
	// ipliği düşürüyor (07 design → karar 13).
	notes.Post("/:id/sections/:sectionId/annotations",
		httpserver.Serve(c.AddSectionAnnotation, fiber.StatusCreated, t))

	notes.Post("/:id/sections/:sectionId/annotations/:annotationId/turns",
		httpserver.Serve(c.AddSectionTurn, fiber.StatusCreated, t))

	notes.Patch(
		"/:id/sections/:sectionId/annotations/:annotationId/turns/:turnId",
		httpserver.Serve(c.UpdateSectionTurn, fiber.StatusOK, t))

	// 200, 204 DEĞİL: halka silindikten sonra ipliğin kalan hâli
	// dönüyor ve istemci onu çiziyor — not tarafıyla aynı.
	notes.Delete(
		"/:id/sections/:sectionId/annotations/:annotationId/turns/:turnId",
		httpserver.Serve(c.DeleteSectionTurn, fiber.StatusOK, t))

	notes.Post("/:id/sections/:sectionId/annotations/:annotationId/tags",
		httpserver.Serve(c.AddSectionTag, fiber.StatusCreated, t))

	notes.Delete(
		"/:id/sections/:sectionId/annotations/:annotationId/tags/:tag",
		httpserver.Serve(c.RemoveSectionTag, fiber.StatusOK, t))

	// Bölümün dil notu uçları: not tarafının aynısı.
	notes.Put(
		"/:id/sections/:sectionId/annotations/:annotationId/form",
		httpserver.Serve(c.SetSectionForm, fiber.StatusOK, t))

	notes.Put(
		"/:id/sections/:sectionId/annotations/:annotationId/turns/:turnId/layout",
		httpserver.Serve(c.SetSectionFormLayout, fiber.StatusOK, t))

	notes.Put(
		"/:id/sections/:sectionId/annotations/:annotationId/part-order",
		httpserver.Serve(c.SetSectionPartOrder, fiber.StatusOK, t))

	// ETİKET UÇLARI (08 design → karar 1).
	//
	// Açıklamanın ALTINDA: etiket açıklamaya takılı ve sahiplik o
	// açıklamanın notu üzerinden kontrol ediliyor.
	//
	// Etiket adı silmede YOLDA geliyor: silinecek şeyi yolun kendisi
	// gösteriyor ve istek gövdesiz kalıyor. Fiber yoldaki adı
	// çözüyor, yani boşluklu ve Türkçe harfli adlar da geçiyor.
	notes.Post("/:id/annotations/:annotationId/tags",
		httpserver.Serve(c.AddTag, fiber.StatusCreated, t))

	// 200, 204 DEĞİL: silindikten sonra notun kalan hâli dönüyor ve
	// istemci hem ipliği hem rayı yeniden çiziyor.
	notes.Delete("/:id/annotations/:annotationId/tags/:tag",
		httpserver.Serve(c.RemoveTag, fiber.StatusOK, t))

	// RESİM UÇLARI (ADR-0033).
	//
	// Yükleme /notes altında: resim bir nota ait ve sahiplik o notun
	// üzerinden kontrol ediliyor.
	//
	// Okuma ise KENDİ KÖKÜNDE (/files/:id). Sebebi: adres gövdenin
	// içine yazılıyor ve orada notun kimliğini taşımak gereksiz bir
	// bağ olurdu — resim başka bir nota taşınsa adres bozulurdu.
	// Sahiplik dosyanın kendi künyesinden okunuyor.
	//
	// İkisi de JSON taşımıyor, o yüzden Serve değil ikizlerini
	// kullanıyorlar.
	notes.Post("/:id/images",
		httpserver.ServeUpload(c.UploadImage, "file", fiber.StatusCreated, t))

	// SİLME UCU YOK. Gövdeden kalkan resmin dosyası diskte kalıyor
	// (öksüz dosya) ve bu bilerek kabul edildi: silme tek yönlü ve
	// gövde kaydı yarıda kalabiliyor — kullanıcı resmi kesip başka
	// yere yapıştırdığında dosyayı silmek, yapıştırdığı resmi yok
	// etmek olurdu (ADR-0033).
	r.Get("/files/:id", httpserver.ServeBlob(q.GetFile, t))

	// ETİKET OKUMA UÇLARI KENDİ KÖKÜNDE (08 design → karar 3, 8).
	//
	// `/notes` altında DEĞİL: etiket evrensel, yani bir notun ya da
	// konu başlığının altında yaşamıyor. Sonucun adresi de bu kökten
	// türüyor ve paylaşılabiliyor.
	r.Get("/tags", httpserver.Serve(q.ListTags, fiber.StatusOK, t))

	// Etiket adı YOLDA. Boşluklu ve Türkçe harfli adlar da geçiyor:
	r.Get("/tags/:tag", httpserver.Serve(q.GetTag, fiber.StatusOK, t))

	// Dört statü /topics altında DEĞİL: konu başlığına bağlı bir kaynak değil,
	// uygulamanın sabiti. Konu başlığı kimliği gerektirmediği için ayrı kökte.
	r.Get("/reading-statuses",
		httpserver.Serve(q.ListReadingStatuses, fiber.StatusOK, t))
}
