package tests

import (
	"testing"
	"time"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/application/contracts"
	"negotiation_room_service/internal/domain/booking"
	"negotiation_room_service/internal/domain/room"
	"negotiation_room_service/internal/domain/schedule"
	"negotiation_room_service/internal/domain/slot"
	"negotiation_room_service/internal/domain/user"
	"negotiation_room_service/internal/persistence/page"
	"negotiation_room_service/testutil"

	"github.com/google/uuid"
)

func TestRoomServiceCreateAndList(t *testing.T) {
	repo := testutil.NewInMemoryRoomRepository()
	service := application.NewRoomService(repo)

	created, err := service.Create(contracts.CreateRoomRequest{Name: "A"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	if created.Name != "A" {
		t.Fatalf("unexpected room name: %s", created.Name)
	}

	items, err := service.List()
	if err != nil {
		t.Fatalf("list rooms: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 room, got %d", len(items))
	}
}

func TestScheduleServiceCreateGeneratesSlotsAndPreventsDuplicate(t *testing.T) {
	roomRepo := testutil.NewInMemoryRoomRepository()
	scheduleRepo := testutil.NewInMemoryScheduleRepository()
	slotRepo := testutil.NewInMemorySlotRepository()

	roomID := uuid.New()
	if err := roomRepo.Create(&room.Room{ID: roomID, Name: "A"}); err != nil {
		t.Fatalf("seed room: %v", err)
	}

	service := application.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	now := time.Now().UTC()
	weekday := now.Weekday()

	created, err := service.Create(contracts.CreateScheduleRequest{
		RoomID:      roomID,
		Weekdays:    []time.Weekday{weekday},
		StartHour:   9,
		StartMinute: 0,
		EndHour:     10,
		EndMinute:   0,
	})
	if err != nil {
		t.Fatalf("create schedule: %v", err)
	}

	if created.RoomID != roomID {
		t.Fatalf("unexpected room id")
	}

	slots, err := slotRepo.List()
	if err != nil {
		t.Fatalf("list slots: %v", err)
	}

	if len(slots) == 0 {
		t.Fatal("expected generated slots")
	}

	_, err = service.Create(contracts.CreateScheduleRequest{
		RoomID:      roomID,
		Weekdays:    []time.Weekday{weekday},
		StartHour:   9,
		StartMinute: 0,
		EndHour:     10,
		EndMinute:   0,
	})
	if err == nil {
		t.Fatal("expected duplicate schedule error")
	}
}

func TestBookingServiceCreateConflictPastAndCancel(t *testing.T) {
	bookingRepo := testutil.NewInMemoryBookingRepository()
	slotRepo := testutil.NewInMemorySlotRepository()
	service := application.NewBookingService(bookingRepo, slotRepo)

	userID := uuid.New()
	roomID := uuid.New()
	scheduleID := uuid.New()

	futureSlot := slot.Slot{
		ID:         uuid.New(),
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartsAt:   time.Now().UTC().Add(2 * time.Hour),
		EndsAt:     time.Now().UTC().Add(150 * time.Minute),
	}
	if err := slotRepo.Create(&futureSlot); err != nil {
		t.Fatalf("seed future slot: %v", err)
	}

	created, err := service.Create(userID, futureSlot.ID)
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}

	if created.Status != booking.StatusActive {
		t.Fatalf("expected active booking")
	}

	_, err = service.Create(userID, futureSlot.ID)
	if err == nil {
		t.Fatal("expected slot conflict")
	}

	cancelled, err := service.Cancel(userID, created.ID)
	if err != nil {
		t.Fatalf("cancel booking: %v", err)
	}

	if cancelled.Status != booking.StatusCancelled {
		t.Fatalf("expected cancelled status")
	}

	cancelledAgain, err := service.Cancel(userID, created.ID)
	if err != nil {
		t.Fatalf("cancel booking again: %v", err)
	}

	if cancelledAgain.Status != booking.StatusCancelled {
		t.Fatalf("expected idempotent cancelled status")
	}

	pastSlot := slot.Slot{
		ID:         uuid.New(),
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartsAt:   time.Now().UTC().Add(-2 * time.Hour),
		EndsAt:     time.Now().UTC().Add(-90 * time.Minute),
	}
	if err := slotRepo.Create(&pastSlot); err != nil {
		t.Fatalf("seed past slot: %v", err)
	}

	if _, err := service.Create(userID, pastSlot.ID); err == nil {
		t.Fatal("expected error when booking past slot")
	}
}

func TestSlotServiceListAvailableByRoomAndDate(t *testing.T) {
	roomRepo := testutil.NewInMemoryRoomRepository()
	scheduleRepo := testutil.NewInMemoryScheduleRepository()
	slotRepo := testutil.NewInMemorySlotRepository()
	bookingRepo := testutil.NewInMemoryBookingRepository()

	roomID := uuid.New()
	scheduleID := uuid.New()
	userID := uuid.New()
	tomorrow := truncateToDayUTC(time.Now().UTC().Add(24 * time.Hour))

	if err := roomRepo.Create(&room.Room{ID: roomID, Name: "A"}); err != nil {
		t.Fatalf("seed room: %v", err)
	}
	if err := scheduleRepo.Create(&schedule.Schedule{
		ID:        scheduleID,
		RoomID:    roomID,
		Weekdays:  []time.Weekday{tomorrow.Weekday()},
		StartTime: schedule.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:   schedule.TimeOfDay{Hour: 10, Minute: 0},
	}); err != nil {
		t.Fatalf("seed schedule: %v", err)
	}

	freeSlot := slot.Slot{
		ID:         uuid.New(),
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartsAt:   tomorrow.Add(9 * time.Hour),
		EndsAt:     tomorrow.Add(9*time.Hour + 30*time.Minute),
	}
	bookedSlot := slot.Slot{
		ID:         uuid.New(),
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartsAt:   tomorrow.Add(9*time.Hour + 30*time.Minute),
		EndsAt:     tomorrow.Add(10 * time.Hour),
	}
	if err := slotRepo.Create(&freeSlot); err != nil {
		t.Fatalf("seed free slot: %v", err)
	}
	if err := slotRepo.Create(&bookedSlot); err != nil {
		t.Fatalf("seed booked slot: %v", err)
	}
	if err := bookingRepo.Create(&booking.Booking{
		ID:     uuid.New(),
		UserID: userID,
		SlotID: bookedSlot.ID,
		Status: booking.StatusActive,
	}); err != nil {
		t.Fatalf("seed booking: %v", err)
	}

	scheduleService := application.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	service := application.NewSlotService(roomRepo, scheduleRepo, slotRepo, bookingRepo, *scheduleService)

	items, err := service.ListAvailableByRoomAndDate(roomID, tomorrow)
	if err != nil {
		t.Fatalf("list available slots: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 available slot, got %d", len(items))
	}
	if items[0].ID != freeSlot.ID {
		t.Fatalf("unexpected slot returned")
	}
}

func TestUserServiceRoleChecks(t *testing.T) {
	userRepo := testutil.NewInMemoryUserRepository()
	roomRepo := testutil.NewInMemoryRoomRepository()
	scheduleRepo := testutil.NewInMemoryScheduleRepository()
	slotRepo := testutil.NewInMemorySlotRepository()
	bookingRepo := testutil.NewInMemoryBookingRepository()

	adminID := uuid.New()
	userID := uuid.New()
	_ = userRepo.Create(user.New(adminID, "admin@example.com", "", user.RoleAdmin))
	_ = userRepo.Create(user.New(userID, "user@example.com", "", user.RoleUser))

	roomService := application.NewRoomService(roomRepo)
	scheduleService := application.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := application.NewSlotService(roomRepo, scheduleRepo, slotRepo, bookingRepo, *scheduleService)
	bookingService := application.NewBookingService(bookingRepo, slotRepo)
	service := application.NewUserService(userRepo, *roomService, *scheduleService, *slotService, *bookingService)

	if _, err := service.CreateRoom(userID, contracts.CreateRoomRequest{Name: "A"}); err == nil {
		t.Fatal("expected forbidden for regular user creating room")
	}

	if _, err := service.CreateRoom(adminID, contracts.CreateRoomRequest{Name: "A"}); err != nil {
		t.Fatalf("admin should create room: %v", err)
	}

	roomID := uuid.New()
	scheduleID := uuid.New()
	start := time.Now().UTC().Add(2 * time.Hour)
	_ = roomRepo.Create(&room.Room{ID: roomID, Name: "B"})
	_ = scheduleRepo.Create(&schedule.Schedule{
		ID:        scheduleID,
		RoomID:    roomID,
		Weekdays:  []time.Weekday{start.Weekday()},
		StartTime: schedule.TimeOfDay{Hour: start.Hour(), Minute: 0},
		EndTime:   schedule.TimeOfDay{Hour: start.Hour() + 1, Minute: 0},
	})
	s := slot.Slot{
		ID:         uuid.New(),
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartsAt:   start,
		EndsAt:     start.Add(30 * time.Minute),
	}
	_ = slotRepo.Create(&s)

	if _, err := service.CreateBooking(adminID, s.ID); err == nil {
		t.Fatal("admin must not create booking")
	}
	if _, err := service.CreateBooking(userID, s.ID); err != nil {
		t.Fatalf("user should create booking: %v", err)
	}

	result, err := service.ListAllBookings(adminID, page.Page{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("admin should list bookings: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("expected total 1, got %d", result.Total)
	}
}

func truncateToDayUTC(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
