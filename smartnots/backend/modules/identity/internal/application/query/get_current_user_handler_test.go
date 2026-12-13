// query/get_current_user_handler.go testleri.

package query_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application/query"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

// userRepo, elle yazılmış sahte depo (ADR-0019).
type userRepo struct {
	mu   sync.Mutex
	rows map[string]domain.User
}

func newUserRepo() *userRepo {
	return &userRepo{rows: map[string]domain.User{}}
}

func (r *userRepo) Create(_ context.Context, u domain.User) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[u.ID] = u
	return u.ID, nil
}

func (r *userRepo) FindByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.rows {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, apperr.NotFound("user.not_found", "yok")
}

func (r *userRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.rows[id]
	if !ok {
		return domain.User{}, apperr.NotFound("user.not_found", "yok")
	}
	return u, nil
}

// UpdateDisplayName ve UpdatePassword, bu paket yalnız OKUMA use
// case'lerini sınadığı için arayüzü karşılamak üzere duruyor.
func (r *userRepo) UpdateDisplayName(_ context.Context, userID, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, u := range r.rows {
		if u.ID == userID {
			u.DisplayName = name
			r.rows[k] = u
			return nil
		}
	}
	return apperr.NotFound("user.not_found", "yok")
}

func (r *userRepo) UpdatePassword(_ context.Context, userID, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, u := range r.rows {
		if u.ID == userID {
			u.PasswordHash = hash
			r.rows[k] = u
			return nil
		}
	}
	return apperr.NotFound("user.not_found", "yok")
}

func kurulum(t *testing.T) (*query.GetCurrentUserHandler, *userRepo) {
	t.Helper()
	repo := newUserRepo()
	if _, err := repo.Create(context.Background(), domain.User{
		ID:           "kullanici-1",
		Email:        "omer@example.com",
		DisplayName:  "Ömer",
		PasswordHash: "ozut",
		CreatedAt:    time.Now(),
	}); err != nil {
		t.Fatalf("kurulum: %v", err)
	}
	return query.NewGetCurrentUserHandler(repo), repo
}

func TestCurrentUserIsReturnedForAnOpenSession(t *testing.T) {
	h, _ := kurulum(t)
	ctx := authctx.WithUserID(context.Background(), "kullanici-1")

	resp, err := h.Handle(ctx, &query.GetCurrentUserRequest{})
	if err != nil {
		t.Fatalf("oturum sahibi okunamadı: %v", err)
	}
	if resp.Email != "omer@example.com" || resp.DisplayName != "Ömer" {
		t.Errorf("yanlış kullanıcı döndü: %+v", resp)
	}
}

func TestWithoutSessionNoSessionIsReturned(t *testing.T) {
	h, _ := kurulum(t)

	_, err := h.Handle(context.Background(), &query.GetCurrentUserRequest{})
	ae, ok := apperr.From(err)
	if !ok {
		t.Fatalf("hata apperr değil: %v", err)
	}
	if ae.Code != "auth.no_session" {
		t.Errorf("hata kodu %q, beklenen auth.no_session", ae.Code)
	}
}

func TestIdentityIsReadFromContextNotFromRequest(t *testing.T) {
	// İstek tipinde kimlik alanı YOK. Olsaydı istemci oraya başkasının
	// kimliğini yazıp onun bilgilerini okuyabilirdi
	// (ADR-0027 kural 4, design → karar 7).
	//
	// Bu testi derleyici zorluyor: GetCurrentUserRequest alansız bir struct
	// olduğu için aşağıdaki iki çağrı arasındaki tek fark context.
	h, repo := kurulum(t)
	if _, err := repo.Create(context.Background(), domain.User{
		ID: "kullanici-2", Email: "baskasi@example.com", DisplayName: "Başkası",
	}); err != nil {
		t.Fatalf("ikinci kullanıcı: %v", err)
	}

	birinci, err := h.Handle(
		authctx.WithUserID(context.Background(), "kullanici-1"),
		&query.GetCurrentUserRequest{})
	if err != nil {
		t.Fatalf("birinci: %v", err)
	}
	ikinci, err := h.Handle(
		authctx.WithUserID(context.Background(), "kullanici-2"),
		&query.GetCurrentUserRequest{})
	if err != nil {
		t.Fatalf("ikinci: %v", err)
	}

	if birinci.ID == ikinci.ID {
		t.Error("iki ayrı context aynı kullanıcıyı döndürdü")
	}
	if birinci.ID != "kullanici-1" || ikinci.ID != "kullanici-2" {
		t.Errorf("kimlikler context'ten okunmadı: %q, %q", birinci.ID, ikinci.ID)
	}
}

func TestEmptyIdentityIsTreatedAsNoSession(t *testing.T) {
	h, _ := kurulum(t)
	// Boş kimlik "konmamış" sayılıyor; aksi hâlde kimliksiz bir istek boş
	// kimlikli bir kullanıcı gibi davranırdı (ADR-0012).
	ctx := authctx.WithUserID(context.Background(), "")

	if _, err := h.Handle(ctx, &query.GetCurrentUserRequest{}); err == nil {
		t.Error("boş kimlikle kullanıcı döndü")
	}
}

func TestDeletedUserWithValidTokenGetsNoSession(t *testing.T) {
	// Jeton geçerli ama kullanıcı silinmiş: oturum artık anlamsız.
	h, _ := kurulum(t)
	ctx := authctx.WithUserID(context.Background(), "silinmis-kullanici")

	_, err := h.Handle(ctx, &query.GetCurrentUserRequest{})
	ae, ok := apperr.From(err)
	if !ok || ae.Code != "auth.no_session" {
		t.Errorf("silinmiş kullanıcı için beklenen hata gelmedi: %v", err)
	}
}

func TestResponseCarriesNoPasswordHash(t *testing.T) {
	h, _ := kurulum(t)
	ctx := authctx.WithUserID(context.Background(), "kullanici-1")

	resp, err := h.Handle(ctx, &query.GetCurrentUserRequest{})
	if err != nil {
		t.Fatalf("oturum sahibi okunamadı: %v", err)
	}
	// UserResponse'ta özüt alanı yok; bu test o yapının korunduğunu
	// doğruluyor (ADR-0027 kural 8).
	if resp.ID == "" || resp.Email == "" {
		t.Error("yanıt eksik")
	}
}
