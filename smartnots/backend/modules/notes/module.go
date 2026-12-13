// ROL:     COMPOSITION
//          notes modülünün composition root'u. Dışa açık TEK dosya:
//          main.go modülün internal/ ağacını Go'nun internal kuralı
//          yüzünden zaten import edemiyor (ADR-0004, ADR-0026).
// KALIP:   -

package notes

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/modules/notes/internal/api"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// Options, modülün kurulumu için gereken her şey.
//
// main.go bunu dolduruyor ve modüle YALNIZ veritabanı, router ve ayarları
// veriyor; handler'ları modül kendisi kuruyor (ADR-0026).
type Options struct {
	DB     *mongo.Database
	Router fiber.Router

	RequestTimeout time.Duration

	// FilesRoot, resim deposunun kök klasörü (ADR-0033).
	//
	// BOŞ OLABİLİR: uygulama yine açılıyor ve yalnız yükleme ucu
	// hata veriyor. Resim kullanmayan bir kurulumu, kullanmadığı bir
	// ayar yüzünden kapatmak yanlış olurdu.
	FilesRoot string

	// FilesMaxBytes, tek bir dosyanın boyut sınırı.
	FilesMaxBytes int64
}

// Module, kurulmuş modül.
type Module struct {
	// Indexes, main.go'nun açılışta kuracağı index'ler. Modül onları
	// KENDİSİ kurmuyor: index kurulumu bütün modüller için tek yerde
	// koşuyor ve bitmeden istek kabul edilmiyor (ADR-0016).
	Indexes []mongodb.IndexSet

	// RebuildSearch, bütün notların arama satırlarını baştan üretir ve
	// kaç satır yazdığını döner.
	//
	// BAKIM İŞİ, istek yolu değil: `server -rebuild-search` ile elle
	// çalışıyor. Bir uç olarak açılmadı — her kullanıcının tetikleyebildiği
	// bir "bütün veriyi baştan yaz" düğmesi olmamalı.
	//
	// Fonksiyon olarak dışa açılıyor çünkü main.go modülün internal/
	// paketini import EDEMEZ (Go'nun internal kuralı, ADR-0026).
	RebuildSearch func(ctx context.Context) (int, error)
}

// New, modülü kurar ve rotalarını kaydeder.
//
// identity'nin aksine hata dönecek bir kurulum adımı yok: bu modülün
// hiçbir parçası yapılandırmadan gelen bir sırra ya da aralık kontrolü
// gerektiren bir sayıya dayanmıyor. İmza yine de hata döndürüyor, çünkü
// sonraki fazlar (not, açıklama, paylaşım) buraya böyle bir adım
// ekleyebilir ve o gün main.go'nun çağrı biçimi değişmesin.
func New(opts Options) (*Module, error) {
	topics := infrastructure.NewTopicRepository(opts.DB)
	noteCounts := infrastructure.NewNoteCounter(opts.DB)
	notes := infrastructure.NewNoteRepository(opts.DB)

	// Bölüm AYRI KOLEKSİYONDA, notun içine gömülü değil (ADR-0036,
	// 10 design → karar 1). ADR-0011'in dört gömme ölçütünden ikisi
	// bölüm için ters cevap veriyor: bir sayfa okunurken diğer
	// sayfaların gövdesi gerekmiyor ve bir bölüme yazmak diğerine
	// dokunmuyor.
	sections := infrastructure.NewSectionRepository(opts.DB)

	// Resmin İKİ saklama yeri var ve ikisi ayrı port: künye Mongo'da,
	// baytlar diskte (ADR-0033).
	tags := infrastructure.NewTagIndex(opts.DB)

	// Arama YALNIZ OKUYAN ayrı bir adaptör, TagIndex gibi. Satırları
	// yazan taraf not deposunun içinde (09 design → karar 7).
	search := infrastructure.NewSearchIndex(opts.DB)
	files := infrastructure.NewFileRepository(opts.DB)
	store := infrastructure.NewDiskFileStore(opts.FilesRoot)

	handlers := api.Handlers{
		Commands: api.Commands{
			CreateTopic: command.NewCreateTopicHandler(topics),
			RenameTopic: command.NewRenameTopicHandler(topics),
			MoveTopic:   command.NewMoveTopicHandler(topics),
			// Silme İKİ depo alıyor: koşul alt başlıklara ve notlara
			// birlikte bakıyor (design → karar 8).
			DeleteTopic: command.NewDeleteTopicHandler(topics, noteCounts),

			// Not açma ve taşıma İKİ depo alıyor: notu yazmak için not
			// deposu, hedef başlığın varlığını ve sahipliğini doğrulamak
			// için başlık deposu.
			CreateNote:    command.NewCreateNoteHandler(notes, topics),
			RenameNote:    command.NewRenameNoteHandler(notes),
			UpdateBody:    command.NewUpdateBodyHandler(notes),
			AddSource:     command.NewAddSourceHandler(notes),
			RemoveSource:  command.NewRemoveSourceHandler(notes),
			SetNoteStatus: command.NewSetNoteStatusHandler(notes),
			MoveNote:      command.NewMoveNoteHandler(notes, topics),
			DeleteNote:    command.NewDeleteNoteHandler(notes, sections),

			// Açıklama ve halka YALNIZ not deposu alıyor: ikisi de
			// notun dokümanının içinde yaşıyor (ADR-0011), ayrı bir
			// koleksiyon ve ayrı bir depo yok.
			AddAnnotation: command.NewAddAnnotationHandler(notes),
			AddTurn:       command.NewAddTurnHandler(notes),
			UpdateTurn:    command.NewUpdateTurnHandler(notes),
			DeleteTurn:    command.NewDeleteTurnHandler(notes),

			// Etiket de YALNIZ not deposu alıyor: açıklamanın içinde
			// yaşıyor, ayrı bir koleksiyon yok (ADR-0011).
			AddTag:    command.NewAddTagHandler(notes),
			RemoveTag: command.NewRemoveTagHandler(notes),

			// Dil notu da yalnız not deposu alıyor: form halkanın
			// içinde, halka da açıklamanın içinde yaşıyor (ADR-0011).
			// Ayrıştırma `domain` tarafında, o yüzden handler'a
			// ayrıştırıcı verilmiyor (design → karar 15).
			SetForm:       command.NewSetFormHandler(notes),
			SetFormLayout: command.NewSetFormLayoutHandler(notes),
			SetPartOrder:  command.NewSetPartOrderHandler(notes),

			// Bölüm handler'ları YALNIZ bölüm deposu alıyor (ADR-0036).
			//
			// `CreateNote` başlık deposunu da alıyordu, çünkü hedef
			// konu başlığının sahipliğini ayrıca doğrulaması
			// gerekiyordu. Burada o yoklama bölüm deposunun kendi
			// içinde: her yazma önce "bu not var mı ve bu kullanıcının
			// mı" diye soruyor. Handler'a bırakılsaydı her yeni
			// handler'ın hatırlaması gerekirdi.
			// Açıklama handler'ları İKİ arayüz alıyor: yazma için
			// `SectionAnnotations`, yanıtı geri okumak için
			// `SectionRepository`. Aynı struct ikisini de karşılıyor
			// ama handler yalnız kullandığı sözleşmeyi görüyor
			// (ADR-0006).
			AddSectionAnnotation: command.NewAddSectionAnnotationHandler(
				sections, sections),
			AddSectionTurn: command.NewAddSectionTurnHandler(
				sections, sections),
			UpdateSectionTurn: command.NewUpdateSectionTurnHandler(
				sections, sections),
			DeleteSectionTurn: command.NewDeleteSectionTurnHandler(
				sections, sections),
			AddSectionTag: command.NewAddSectionTagHandler(
				sections, sections),
			RemoveSectionTag: command.NewRemoveSectionTagHandler(
				sections, sections),
			SetSectionForm: command.NewSetSectionFormHandler(
				sections, sections),
			SetSectionFormLayout: command.NewSetSectionFormLayoutHandler(
				sections, sections),
			SetSectionPartOrder: command.NewSetSectionPartOrderHandler(
				sections, sections),

			CreateSection:     command.NewCreateSectionHandler(sections),
			RenameSection:     command.NewRenameSectionHandler(sections),
			UpdateSectionBody: command.NewUpdateSectionBodyHandler(sections),
			ReorderSection:    command.NewReorderSectionHandler(sections),
			DeleteSection:     command.NewDeleteSectionHandler(sections),

			// Resim yükleme ÜÇ parça alıyor: notun sahipliğini
			// doğrulamak için not deposu, künye için dosya deposu,
			// baytlar için disk. Baytlarla künyenin ayrı yerlerde
			// durması ADR-0033'ün kararı.
			UploadImage: command.NewUploadImageHandler(
				notes, files, store, opts.FilesMaxBytes),
		},
		Queries: api.Queries{
			ListTopics: query.NewListTopicsHandler(topics),
			GetSubtree: query.NewGetSubtreeHandler(topics),
			// Statü listesi DEPO ALMIYOR: dört ad sabit ve kodda duruyor.
			ListReadingStatuses: query.NewListReadingStatusesHandler(),

			ListNotes:  query.NewListNotesHandler(notes, topics),
			GetNote:    query.NewGetNoteHandler(notes),
			CountNotes: query.NewCountNotesHandler(notes),
			GetDeskSummary: query.NewGetDeskSummaryHandler(
				infrastructure.NewDeskSummary(opts.DB)),
			GetFile: query.NewGetFileHandler(files, store),

			// Etiket okuması AYRI bir adaptör alıyor: toplama yapan,
			// yalnız okuyan bir sorgu — NoteCounter ile aynı sebeple.
			ListTags: query.NewListTagsHandler(tags),
			GetTag:   query.NewGetTagHandler(tags),

			ListSections: query.NewListSectionsHandler(sections),
			GetSection:   query.NewGetSectionHandler(sections),
			ListSectionReferrers: query.NewListSectionReferrersHandler(
				sections),

			SearchNotes: query.NewSearchNotesHandler(search),
		},
	}

	api.Register(opts.Router, api.Options{
		Handlers:       handlers,
		RequestTimeout: opts.RequestTimeout,
	})

	return &Module{
		RebuildSearch: notes.RebuildSearch,

		Indexes: []mongodb.IndexSet{
			infrastructure.TopicIndexes(),
			infrastructure.NoteIndexes(),
			infrastructure.FileIndexes(),
			infrastructure.TagIndexes(),
			infrastructure.SearchIndexes(),
			infrastructure.SectionIndexes(),
			infrastructure.SectionTagIndexes(),
		},
	}, nil
}
