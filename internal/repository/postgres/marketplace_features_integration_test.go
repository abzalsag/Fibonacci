package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"
)

type marketplaceTestFixture struct {
	userID    string
	productID string
	storeID   string
	offerID   string
}

func newMarketplaceTestFixture(t *testing.T) (*marketplaceTestFixture, context.Context) {
	t.Helper()

	pool := newUsersIntegrationPool(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	fixture := &marketplaceTestFixture{}

	err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, full_name)
		VALUES ($1, $2, $3)
		RETURNING id::text
	`, "marketplace-"+suffix+"@example.test", "test-hash", "Marketplace Test User").
		Scan(&fixture.userID)
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO products (title, brand, model)
		VALUES ($1, $2, $3)
		RETURNING id::text
	`, "Marketplace Test Product "+suffix, "TestBrand", "Model-"+suffix).
		Scan(&fixture.productID)
	if err != nil {
		t.Fatalf("create test product: %v", err)
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug)
		VALUES ($1, $2)
		RETURNING id::text
	`, "Marketplace Test Store", "marketplace-"+suffix).
		Scan(&fixture.storeID)
	if err != nil {
		t.Fatalf("create test store: %v", err)
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO offers (product_id, store_id, price, currency, product_url)
		VALUES ($1, $2, 100000, 'KZT', 'https://example.test/product')
		RETURNING id::text
	`, fixture.productID, fixture.storeID).Scan(&fixture.offerID)
	if err != nil {
		t.Fatalf("create test offer: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id = $1", fixture.userID)
		_, _ = pool.Exec(ctx, "DELETE FROM products WHERE id = $1", fixture.productID)
		_, _ = pool.Exec(ctx, "DELETE FROM stores WHERE id = $1", fixture.storeID)
	})

	return fixture, ctx
}

func TestFeaturesRepositoryIntegration_Favorites(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	repo := NewFeaturesRepository(pool)

	if err := repo.AddFavorite(ctx, fixture.userID, fixture.productID); err != nil {
		t.Fatalf("add favorite: %v", err)
	}

	if err := repo.AddFavorite(ctx, fixture.userID, fixture.productID); err != nil {
		t.Fatalf("add duplicate favorite: %v", err)
	}

	favorites, err := repo.ListFavorites(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("list favorites: %v", err)
	}

	if len(favorites) != 1 {
		t.Fatalf("expected exactly 1 favorite, got %d", len(favorites))
	}

	if favorites[0].ProductID != fixture.productID {
		t.Errorf("favorite product ID = %q, want %q",
			favorites[0].ProductID, fixture.productID)
	}

	if err := repo.RemoveFavorite(ctx, fixture.userID, fixture.productID); err != nil {
		t.Fatalf("remove favorite: %v", err)
	}

	favorites, err = repo.ListFavorites(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("list favorites after removal: %v", err)
	}

	if len(favorites) != 0 {
		t.Fatalf("expected 0 favorites after removal, got %d", len(favorites))
	}
}

func TestFeaturesRepositoryIntegration_PriceAlertsAndHistory(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	repo := NewFeaturesRepository(pool)

	alert, err := repo.CreatePriceAlert(ctx, fixture.userID, fixture.productID, 90000)
	if err != nil {
		t.Fatalf("create price alert: %v", err)
	}

	if alert.ID == "" || !alert.IsActive {
		t.Fatalf("unexpected created alert: %+v", alert)
	}

	updated, err := repo.CreatePriceAlert(ctx, fixture.userID, fixture.productID, 80000)
	if err != nil {
		t.Fatalf("update existing price alert: %v", err)
	}

	if updated.ID != alert.ID {
		t.Errorf("alert ID changed after upsert: %q != %q", updated.ID, alert.ID)
	}

	if updated.TargetPrice != 80000 {
		t.Errorf("updated target price = %v, want 80000", updated.TargetPrice)
	}

	alerts, err := repo.ListPriceAlerts(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("list price alerts: %v", err)
	}

	if len(alerts) != 1 {
		t.Fatalf("expected 1 price alert, got %d", len(alerts))
	}

	if _, err := repo.CreatePriceAlert(ctx, fixture.userID, fixture.productID, -1); err == nil {
		t.Fatal("expected error for negative target price")
	}

	if err := repo.DeletePriceAlert(ctx, fixture.userID, alert.ID); err != nil {
		t.Fatalf("delete price alert: %v", err)
	}

	alerts, err = repo.ListPriceAlerts(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("list alerts after deletion: %v", err)
	}

	if len(alerts) != 0 {
		t.Fatalf("expected 0 alerts after deletion, got %d", len(alerts))
	}

	if err := repo.RecordPrice(ctx, fixture.offerID, 95000); err != nil {
		t.Fatalf("record first price: %v", err)
	}

	if err := repo.RecordPrice(ctx, fixture.offerID, 90000); err != nil {
		t.Fatalf("record second price: %v", err)
	}

	history, err := repo.PriceHistory(ctx, fixture.offerID)
	if err != nil {
		t.Fatalf("get price history: %v", err)
	}

	if len(history) != 2 {
		t.Fatalf("expected 2 price history records, got %d", len(history))
	}

	if history[0].Price != 95000 && history[0].Price != 90000 {
		t.Errorf("unexpected first history price: %v", history[0].Price)
	}

	if err := repo.RecordPrice(ctx, fixture.offerID, -100); err == nil {
		t.Fatal("expected error for negative historical price")
	}
}

func TestReviewsRepositoryIntegration_CRUDAndSummary(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	repo := NewReviewsRepository(pool)

	review, err := repo.Create(
		ctx, fixture.userID, fixture.productID, 5, "Excellent product",
	)
	if err != nil {
		t.Fatalf("create review: %v", err)
	}

	if review.ID == "" || review.Rating != 5 {
		t.Fatalf("unexpected created review: %+v", review)
	}

	updated, err := repo.Create(
		ctx, fixture.userID, fixture.productID, 4, "Updated review",
	)
	if err != nil {
		t.Fatalf("update review: %v", err)
	}

	if updated.ID != review.ID {
		t.Errorf("review ID changed after upsert: %q != %q", updated.ID, review.ID)
	}

	if updated.Rating != 4 || updated.Comment != "Updated review" {
		t.Errorf("review was not updated correctly: %+v", updated)
	}

	if _, err := repo.Create(
		ctx, fixture.userID, fixture.productID, 6, "Invalid rating",
	); err == nil {
		t.Fatal("expected error for rating above 5")
	}

	reviews, err := repo.List(ctx, fixture.productID, 20, 0)
	if err != nil {
		t.Fatalf("list reviews: %v", err)
	}

	if len(reviews) != 1 {
		t.Fatalf("expected 1 review, got %d", len(reviews))
	}

	if reviews[0].FullName != "Marketplace Test User" {
		t.Errorf("review full name = %q", reviews[0].FullName)
	}

	summary, err := repo.Summary(ctx, fixture.productID)
	if err != nil {
		t.Fatalf("get review summary: %v", err)
	}

	if summary.ReviewCount != 1 {
		t.Errorf("review count = %d, want 1", summary.ReviewCount)
	}

	if summary.AverageRating != 4 {
		t.Errorf("average rating = %v, want 4", summary.AverageRating)
	}

	if err := repo.Delete(ctx, fixture.userID, review.ID); err != nil {
		t.Fatalf("delete review: %v", err)
	}

	summary, err = repo.Summary(ctx, fixture.productID)
	if err != nil {
		t.Fatalf("get summary after deletion: %v", err)
	}

	if summary.ReviewCount != 0 || summary.AverageRating != 0 {
		t.Errorf("unexpected summary after deletion: %+v", summary)
	}
}

func TestQARepositoryIntegration_QuestionsAndAnswers(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	repo := NewQARepository(pool)

	question, err := repo.CreateQuestion(
		ctx, fixture.userID, fixture.productID, "Is this product available?",
	)
	if err != nil {
		t.Fatalf("create question: %v", err)
	}

	if question.ID == "" {
		t.Fatal("created question has empty ID")
	}

	answer, err := repo.CreateAnswer(
		ctx, fixture.userID, question.ID, "Yes, it is available.",
	)
	if err != nil {
		t.Fatalf("create answer: %v", err)
	}

	if answer.ID == "" || answer.Answer != "Yes, it is available." {
		t.Fatalf("unexpected created answer: %+v", answer)
	}

	if _, err := repo.CreateQuestion(
		ctx, fixture.userID, fixture.productID, "ab",
	); err == nil {
		t.Fatal("expected error for question shorter than 3 characters")
	}

	if _, err := repo.CreateAnswer(
		ctx, fixture.userID, question.ID, "",
	); err == nil {
		t.Fatal("expected error for empty answer")
	}

	questions, err := repo.ListByProduct(ctx, fixture.productID, 20, 0)
	if err != nil {
		t.Fatalf("list product questions: %v", err)
	}

	if len(questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(questions))
	}

	if questions[0].FullName != "Marketplace Test User" {
		t.Errorf("question full name = %q", questions[0].FullName)
	}

	if len(questions[0].Answers) != 1 {
		t.Fatalf("expected 1 answer, got %d", len(questions[0].Answers))
	}

	if questions[0].Answers[0].Answer != "Yes, it is available." {
		t.Errorf("unexpected answer: %q", questions[0].Answers[0].Answer)
	}

	if err := repo.DeleteQuestion(ctx, fixture.userID, question.ID); err != nil {
		t.Fatalf("delete question: %v", err)
	}

	questions, err = repo.ListByProduct(ctx, fixture.productID, 20, 0)
	if err != nil {
		t.Fatalf("list questions after deletion: %v", err)
	}

	if len(questions) != 0 {
		t.Fatalf("expected 0 questions after deletion, got %d", len(questions))
	}

	var answerCount int
	err = pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM product_answers WHERE question_id = $1",
		question.ID,
	).Scan(&answerCount)
	if err != nil {
		t.Fatalf("count answers after question deletion: %v", err)
	}

	if answerCount != 0 {
		t.Errorf("expected question deletion to cascade to answers, got %d", answerCount)
	}
}

func TestNotificationsRepositoryIntegration_List(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	featuresRepo := NewFeaturesRepository(pool)
	notificationsRepo := NewNotificationsRepository(pool)

	alert, err := featuresRepo.CreatePriceAlert(
		ctx,
		fixture.userID,
		fixture.productID,
		90000,
	)
	if err != nil {
		t.Fatalf("create price alert: %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO price_alert_events (
			alert_id, product_id, current_price, target_price
		)
		VALUES ($1, $2, $3, $4)
	`, alert.ID, fixture.productID, 85000, 90000)
	if err != nil {
		t.Fatalf("create price alert event: %v", err)
	}

	notifications, err := notificationsRepo.List(ctx, fixture.userID, 20)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}

	if len(notifications) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(notifications))
	}

	item := notifications[0]

	if item.ProductID != fixture.productID {
		t.Errorf("product ID = %q, want %q", item.ProductID, fixture.productID)
	}

	if item.ProductTitle == "" {
		t.Error("notification product title is empty")
	}

	if item.CurrentPrice != 85000 {
		t.Errorf("current price = %v, want 85000", item.CurrentPrice)
	}

	if item.TargetPrice != 90000 {
		t.Errorf("target price = %v, want 90000", item.TargetPrice)
	}

	if item.ID == "" {
		t.Error("notification ID is empty")
	}
}

func TestEngagementRepositoryIntegration_UserPreferences(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	fixture, ctx := newMarketplaceTestFixture(t)

	repo := NewEngagementRepository(pool)

	defaults, err := repo.Preferences(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("get default preferences: %v", err)
	}

	if !defaults.EmailNotifications ||
		!defaults.PriceAlertNotifications ||
		!defaults.ProductRecommendations {
		t.Fatalf("unexpected default preferences: %+v", defaults)
	}

	updated := UserPreferences{
		EmailNotifications:      false,
		PriceAlertNotifications: true,
		ProductRecommendations:  false,
	}

	if err := repo.UpdatePreferences(ctx, fixture.userID, updated); err != nil {
		t.Fatalf("update preferences: %v", err)
	}

	actual, err := repo.Preferences(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("get updated preferences: %v", err)
	}

	if actual != updated {
		t.Errorf("preferences = %+v, want %+v", actual, updated)
	}

	updated.EmailNotifications = true

	if err := repo.UpdatePreferences(ctx, fixture.userID, updated); err != nil {
		t.Fatalf("update preferences second time: %v", err)
	}

	actual, err = repo.Preferences(ctx, fixture.userID)
	if err != nil {
		t.Fatalf("get preferences after second update: %v", err)
	}

	if actual != updated {
		t.Errorf("preferences after upsert = %+v, want %+v", actual, updated)
	}
}
