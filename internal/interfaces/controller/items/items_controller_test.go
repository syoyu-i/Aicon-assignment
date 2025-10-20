package controller_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"Aicon-assignment/internal/domain/entity"
	"Aicon-assignment/internal/interfaces/controller"
	"Aicon-assignment/internal/usecase"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// --- モックリポジトリ（DBを模倣） ---
type mockItemRepo struct{}

func (m *mockItemRepo) FindByID(ctx context.Context, id int64) (*entity.Item, error) {
	return &entity.Item{
		ID:            id,
		Name:          "ロレックス デイトナ",
		Category:      "時計",
		Brand:         "ROLEX",
		PurchasePrice: 1500000,
		PurchaseDate:  "2023-01-15",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}, nil
}

func (m *mockItemRepo) UpdateItem(ctx context.Context, item *entity.Item) error { return nil }
func (m *mockItemRepo) FindAll(ctx context.Context) ([]*entity.Item, error)     { return nil, nil }
func (m *mockItemRepo) Create(ctx context.Context, item *entity.Item) (*entity.Item, error) {
	return nil, nil
}
func (m *mockItemRepo) Delete(ctx context.Context, id int64) error                       { return nil }
func (m *mockItemRepo) GetSummaryByCategory(ctx context.Context) (map[string]int, error) { return nil, nil }

// --- PATCH /items/{id} のユニットテスト ---
func TestUpdateItemHandler(t *testing.T) {
	e := echo.New()
	mockRepo := &mockItemRepo{}
	itemUsecase := usecase.NewItemUsecase(mockRepo)
	handler := controller.NewItemHandler(itemUsecase)

	// リクエストJSON
	reqBody := map[string]interface{}{
		"brand": "OMEGA",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPatch, "/items/1", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("1")

	// 実行
	err := handler.UpdateItem(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	// レスポンスJSONを確認
	var item entity.Item
	err = json.Unmarshal(rec.Body.Bytes(), &item)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), item.ID)
	assert.Equal(t, "ROLEX", item.Brand) // モックでは既定値ROLEXのまま
}
