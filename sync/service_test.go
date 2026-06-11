package sync

import (
	"context"
	"testing"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestNewService(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	svc := NewService(client, "000000000001", store, config)

	if svc == nil {
		t.Fatal("NewService returned nil")
	}
	if svc.address != "000000000001" {
		t.Errorf("expected address '000000000001', got %s", svc.address)
	}
	if svc.config.LoadProfileDays != config.LoadProfileDays {
		t.Errorf("expected LoadProfileDays %d, got %d", config.LoadProfileDays, svc.config.LoadProfileDays)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.LoadProfileDays != 36 {
		t.Errorf("expected LoadProfileDays 36, got %d", cfg.LoadProfileDays)
	}
	if cfg.DailyFreezeDays != 90 {
		t.Errorf("expected DailyFreezeDays 90, got %d", cfg.DailyFreezeDays)
	}
	if cfg.MonthlyFreezeMonths != 12 {
		t.Errorf("expected MonthlyFreezeMonths 12, got %d", cfg.MonthlyFreezeMonths)
	}
	if cfg.BatchSize != 100 {
		t.Errorf("expected BatchSize 100, got %d", cfg.BatchSize)
	}
	if cfg.SyncInterval != 30*time.Minute {
		t.Errorf("expected SyncInterval 30m, got %v", cfg.SyncInterval)
	}
	if cfg.TimeSyncThreshold != 5*time.Minute {
		t.Errorf("expected TimeSyncThreshold 5m, got %v", cfg.TimeSyncThreshold)
	}
	if cfg.AutoSyncOnStart != false {
		t.Error("expected AutoSyncOnStart false")
	}
}

func TestMemoryCheckpointStore_SaveLoadDelete(t *testing.T) {
	store := NewMemoryCheckpointStore()
	ctx := context.Background()

	cp := &Checkpoint{
		MeterAddress: "000000000001",
		TaskType:     TaskIdentity,
		State:        StateRunning,
		LastSeq:      3,
		RecordsRead:  3,
		UpdatedAt:    time.Now(),
	}

	if err := store.Save(ctx, cp); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := store.Load(ctx, "000000000001", string(TaskIdentity))
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded == nil {
		t.Fatal("Load returned nil")
	}
	if loaded.MeterAddress != cp.MeterAddress {
		t.Errorf("expected MeterAddress %s, got %s", cp.MeterAddress, loaded.MeterAddress)
	}
	if loaded.TaskType != cp.TaskType {
		t.Errorf("expected TaskType %s, got %s", cp.TaskType, loaded.TaskType)
	}
	if loaded.State != cp.State {
		t.Errorf("expected State %s, got %s", cp.State, loaded.State)
	}
	if loaded.LastSeq != cp.LastSeq {
		t.Errorf("expected LastSeq %d, got %d", cp.LastSeq, loaded.LastSeq)
	}

	if err := store.Delete(ctx, "000000000001", string(TaskIdentity)); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	loaded, err = store.Load(ctx, "000000000001", string(TaskIdentity))
	if err != nil {
		t.Fatalf("Load after delete failed: %v", err)
	}
	if loaded != nil {
		t.Error("expected nil after delete")
	}
}

func TestMemoryCheckpointStore_LoadNonExistent(t *testing.T) {
	store := NewMemoryCheckpointStore()
	ctx := context.Background()

	loaded, err := store.Load(ctx, "000000000001", string(TaskIdentity))
	if err != nil {
		t.Fatalf("Load non-existent failed: %v", err)
	}
	if loaded != nil {
		t.Error("expected nil for non-existent checkpoint")
	}
}

func TestFullSync(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	svc := NewService(client, "000000000001", store, config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := svc.FullSync(ctx)
	if err != nil {
		t.Fatalf("FullSync failed: %v", err)
	}

	progress := svc.GetProgress()
	if len(progress) == 0 {
		t.Error("expected progress entries after FullSync")
	}
}

func TestCancel(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	svc := NewService(client, "000000000001", store, config)

	svc.Cancel()

	svc.mu.Lock()
	cancelFn := svc.cancel
	svc.mu.Unlock()

	if cancelFn != nil {
		t.Error("expected cancel to be nil after Cancel()")
	}
}

func TestGetProgress(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	svc := NewService(client, "000000000001", store, config)

	progress := svc.GetProgress()
	if len(progress) != 0 {
		t.Errorf("expected empty progress, got %d entries", len(progress))
	}
}

func TestValidateData(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	svc := NewService(client, "000000000001", store, config)

	ctx := context.Background()

	report, err := svc.ValidateData(ctx)
	if err != nil {
		t.Fatalf("ValidateData failed: %v", err)
	}
	if report == nil {
		t.Fatal("ValidateData returned nil report")
	}
	if report.TotalRecords != 6 {
		t.Errorf("expected TotalRecords 6, got %d", report.TotalRecords)
	}
	if report.MissingRecords != 6 {
		t.Errorf("expected MissingRecords 6, got %d", report.MissingRecords)
	}
	if report.QualityScore != 0 {
		t.Errorf("expected QualityScore 0, got %f", report.QualityScore)
	}
}

func TestValidateDataWithCompletedTasks(t *testing.T) {
	mockTransport := transport.NewMockTransport()
	client := dlt645.NewClient(mockTransport)
	store := NewMemoryCheckpointStore()
	config := DefaultConfig()

	ctx := context.Background()

	cp := &Checkpoint{
		MeterAddress: "000000000001",
		TaskType:     TaskIdentity,
		State:        StateComplete,
		RecordsRead:  4,
		UpdatedAt:    time.Now(),
	}
	if err := store.Save(ctx, cp); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	svc := NewService(client, "000000000001", store, config)

	report, err := svc.ValidateData(ctx)
	if err != nil {
		t.Fatalf("ValidateData failed: %v", err)
	}
	if report.TotalRecords != 6 {
		t.Errorf("expected TotalRecords 6, got %d", report.TotalRecords)
	}
	if report.MissingRecords != 5 {
		t.Errorf("expected MissingRecords 5, got %d", report.MissingRecords)
	}
}
