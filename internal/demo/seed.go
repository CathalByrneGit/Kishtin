package demo

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/cathalbyrnegit/kishtin/internal/auth"
	"github.com/cathalbyrnegit/kishtin/internal/clock"
	"github.com/cathalbyrnegit/kishtin/internal/haccp"
	"github.com/cathalbyrnegit/kishtin/internal/menu"
	"github.com/cathalbyrnegit/kishtin/internal/orders"
	"github.com/cathalbyrnegit/kishtin/internal/service"
)

// Everything here is invented. The password and PINs are published: the demo
// holds nothing that needs protecting.
const (
	restaurant      = "The Synthetic Kitchen"
	managerName     = "Máire Manager"
	managerPassword = "kitchen-demo"
	managerPIN      = "9999"
	historyDays     = 14
)

// seeder writes the kitchen through the service, as staff would, so every
// record is checked and chained for real.
type seeder struct {
	ctx           context.Context
	svc           *service.Service
	manager, cook *auth.Principal
	dishes        map[string]string
}

// step is one thing that happened in the invented kitchen, and when.
type step struct {
	at time.Time
	do func() error
}

func seed(ctx context.Context, svc *service.Service, clk *Clock, now time.Time) (Login, error) {
	local := now.In(clock.Dublin)
	// at is a Dublin time of day, daysAgo days before today.
	at := func(daysAgo, hour, minute int) time.Time {
		return time.Date(local.Year(), local.Month(), local.Day()-daysAgo, hour, minute, 0, 0, clock.Dublin)
	}
	s := &seeder{ctx: ctx, svc: svc, dishes: map[string]string{}}

	clk.SetTo(at(historyDays, 9, 0))
	deviceKey, err := s.setUp()
	if err != nil {
		return Login{}, err
	}

	var steps []step
	add := func(when time.Time, do func() error) {
		// Nothing has happened yet that is after now.
		if !when.After(now) {
			steps = append(steps, step{when, do})
		}
	}
	s.history(add, at)
	s.openOrders(add, now)
	// The clock only moves forwards, so everything happens in time order.
	slices.SortStableFunc(steps, func(a, b step) int { return a.at.Compare(b.at) })
	for _, st := range steps {
		if st.at.After(clk.Now()) {
			clk.SetTo(st.at)
		}
		if err := st.do(); err != nil {
			return Login{}, fmt.Errorf("at %s: %w", st.at.In(clock.Dublin).Format("2 Jan 15:04"), err)
		}
	}

	// Log in on real time, so the session lasts as long as it should.
	clk.Reset()
	caller, err := svc.Authenticate(ctx, deviceKey, "")
	if err != nil {
		return Login{}, err
	}
	login, err := svc.LoginPassword(ctx, caller, s.manager.User.ID, managerPassword)
	if err != nil {
		return Login{}, err
	}
	return Login{DeviceKey: deviceKey, Login: login}, nil
}

// setUp makes the restaurant, its staff and its menu, and returns the demo
// screen's device key.
func (s *seeder) setUp() (string, error) {
	first, err := s.svc.SetupFromScreen(s.ctx, service.FirstRun{
		Restaurant: restaurant, Name: managerName, Password: managerPassword, PIN: managerPIN, Device: "Demo screen",
	})
	if err != nil {
		return "", err
	}
	caller, err := s.svc.Authenticate(s.ctx, first.DeviceKey, "")
	if err != nil {
		return "", err
	}
	principal := func(u auth.User, m auth.Method) *auth.Principal {
		return &auth.Principal{User: u, Method: m, Device: caller.Key.ID, DeviceName: caller.Key.Name}
	}
	s.manager = principal(first.User, auth.MethodPassword)

	for _, nu := range []service.NewUser{
		{Name: "Aoife Chef", Role: auth.RoleHeadChef, PIN: "2222"},
		{Name: "Liam Cook", Role: auth.RoleLineCook, PIN: "1234"},
		{Name: "Niamh Floor", Role: auth.RoleFrontOfHouse, PIN: "3333"},
	} {
		u, err := s.svc.CreateUser(s.ctx, s.manager, nu)
		if err != nil {
			return "", err
		}
		if u.Role == auth.RoleLineCook {
			s.cook = principal(u, auth.MethodPIN)
		}
	}
	return first.DeviceKey, s.menu()
}

func (s *seeder) menu() error {
	checked := true
	stations, equipment := map[string]string{}, map[string]string{}
	for i, st := range []struct {
		name, equipment string
		slots           int
	}{
		{"Grill", "Flat-top", 3},
		{"Fryer", "Twin fryer", 2},
		{"Cold section", "", 0},
		{"Pastry", "Oven", 4},
	} {
		station, err := s.svc.CreateStation(s.ctx, s.manager, service.StationInput{Name: st.name, Position: i + 1})
		if err != nil {
			return err
		}
		stations[st.name] = station.ID
		if st.equipment == "" {
			continue
		}
		e, err := s.svc.CreateEquipment(s.ctx, s.manager, service.EquipmentInput{StationID: station.ID, Name: st.equipment, Slots: st.slots})
		if err != nil {
			return err
		}
		equipment[st.name] = e.ID
	}
	for _, d := range []struct {
		name              string
		course            menu.Course
		station           string
		cook, rest, plate int
		allergens         []string
	}{
		{"Soup of the day", menu.CourseStarter, "Cold section", 120, 0, 45, []string{"celery", "milk"}},
		{"Beetroot salad", menu.CourseStarter, "Cold section", 0, 0, 120, []string{"nuts", "mustard"}},
		{"House burger", menu.CourseMain, "Grill", 480, 120, 60, []string{"gluten", "eggs", "milk"}},
		{"Ribeye steak", menu.CourseMain, "Grill", 600, 300, 60, []string{"milk"}},
		{"Fish and chips", menu.CourseMain, "Fryer", 420, 0, 60, []string{"fish", "gluten"}},
		{"Apple crumble", menu.CourseDessert, "Pastry", 300, 60, 45, []string{"gluten", "milk"}},
	} {
		dish, err := s.svc.CreateDish(s.ctx, s.manager, service.DishInput{
			Name: d.name, Course: d.course, StationID: stations[d.station], EquipmentID: equipment[d.station],
			CookSeconds: d.cook, RestSeconds: d.rest, PlateSeconds: d.plate, HoldSeconds: 120, Batchable: true,
			Allergens: &d.allergens, AllergensChecked: &checked,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", d.name, err)
		}
		s.dishes[d.name] = dish.ID
	}
	return nil
}

func (s *seeder) log(t haccp.RecordType, r haccp.Reading, action string) error {
	_, err := s.svc.LogRecord(s.ctx, s.cook, service.NewRecord{Type: t, Reading: r, CorrectiveAction: action})
	return err
}

func (s *seeder) temperature(unit string, c float64, action string) func() error {
	t := haccp.RecordFridge
	if unit == "Chest freezer" {
		t = haccp.RecordFreezer
	}
	return func() error { return s.log(t, haccp.Reading{Unit: unit, TempC: &c}, action) }
}

// history is two weeks of HACCP checks. Readings come from fixed lists, so
// every visit sees the same kitchen.
func (s *seeder) history(add func(time.Time, func() error), at func(daysAgo, hour, minute int) time.Time) {
	walkIn := []float64{3.4, 2.8, 3.9, 4.2, 3.1, 3.6, 2.9}
	prep := []float64{3.8, 4.4, 3.1, 4.6, 3.5, 4.0, 3.3}
	freezer := []float64{-18.9, -19.5, -18.4, -19.1, -18.7, -19.3, -18.6}
	yes := true
	fridges := func(day, hour, minute, n int) {
		add(at(day, hour, minute), s.temperature("Walk-in fridge", walkIn[n%len(walkIn)], ""))
		if day == 3 && hour == 16 {
			add(at(day, hour, minute), s.temperature("Prep fridge", 8.4, "Moved food to a working unit"))
			add(at(day, 17, 5), s.temperature("Prep fridge", 4.1, ""))
		} else {
			add(at(day, hour, minute), s.temperature("Prep fridge", prep[n%len(prep)], ""))
		}
		add(at(day, hour, minute), s.temperature("Chest freezer", freezer[n%len(freezer)], ""))
	}
	cleaning := haccp.DefaultLists().CleaningTasks
	for day := historyDays; day >= 1; day-- {
		fridges(day, 9, 15, day*2)
		if day%2 == 1 {
			temp := 3.0
			add(at(day, 10, 20), func() error {
				return s.log(haccp.RecordDelivery, haccp.Reading{Supplier: "Synthetic Farm Foods", Product: "Chicken",
					DeliveryKind: haccp.DeliveryChilled, TempC: &temp, PackagingOK: &yes, InDate: &yes, VehicleOK: &yes}, "")
			})
		}
		add(at(day, 13, 5), func() error {
			temp := 78.0
			return s.log(haccp.RecordCook, haccp.Reading{Food: "House burger", TempC: &temp}, "")
		})
		fridges(day, 16, 30, day*2+1)
		for _, task := range cleaning {
			add(at(day, 22, 10), func() error {
				return s.log(haccp.RecordCleaning, haccp.Reading{Task: task.Task, Done: &yes}, "")
			})
		}
	}
	fridges(0, 9, 15, 0)
}

// openOrders are the tables and the takeaway in the kitchen as the visitor
// arrives, each in a different state.
func (s *seeder) openOrders(add func(time.Time, func() error), now time.Time) {
	ago := func(minutes float64) time.Time { return now.Add(-time.Duration(minutes * float64(time.Minute))) }
	item := func(dish string, n int) service.NewItem { return service.NewItem{DishID: s.dishes[dish], Quantity: n} }
	// open adds an order and returns where it will be once created.
	open := func(minutes float64, in func() service.NewOrder) *orders.Order {
		o := &orders.Order{}
		add(ago(minutes), func() (err error) {
			*o, err = s.svc.CreateOrder(s.ctx, s.manager, in())
			return err
		})
		return o
	}
	fire := func(minutes float64, o *orders.Order, c menu.Course) {
		add(ago(minutes), func() error {
			_, err := s.svc.FireCourse(s.ctx, s.manager, o.ID, c)
			return err
		})
	}
	// step moves every item of a course one state on.
	step := func(minutes float64, o *orders.Order, c menu.Course, to orders.State) {
		add(ago(minutes), func() error {
			var ids []string
			for _, it := range o.Items {
				if it.Course == c && (to != "" || it.State != orders.StateReady) {
					ids = append(ids, it.ID)
				}
			}
			moved, err := s.svc.MoveItems(s.ctx, s.manager, service.ItemMove{ItemIDs: ids, To: to})
			for _, m := range moved {
				if m.ID == o.ID {
					*o = m
				}
			}
			return err
		})
	}
	table := func(name string, covers int, items ...string) func() service.NewOrder {
		return func() service.NewOrder {
			in := service.NewOrder{Kind: orders.KindTable, Table: name, Covers: covers}
			for _, dish := range items {
				in.Items = append(in.Items, item(dish, 1))
			}
			return in
		}
	}

	t4 := open(11, table("4", 2, "House burger", "House burger"))
	fire(10, t4, menu.CourseMain)
	step(7, t4, menu.CourseMain, orders.StateCooking)

	t7 := open(9, table("7", 3, "Soup of the day", "Soup of the day", "Beetroot salad", "Fish and chips", "Fish and chips", "Fish and chips"))
	fire(8.5, t7, menu.CourseStarter)
	step(8, t7, menu.CourseStarter, orders.StateCooking)
	step(5, t7, menu.CourseStarter, orders.StatePlating)
	step(4, t7, menu.CourseStarter, orders.StateReady)

	t2 := open(4, func() service.NewOrder {
		in := table("2", 2, "Ribeye steak", "Fish and chips")()
		in.Allergy, in.Notes = true, "Nut allergy"
		return in
	})
	fire(3.5, t2, menu.CourseMain)

	open(3, func() service.NewOrder {
		return service.NewOrder{Kind: orders.KindTakeaway, Name: "Synthetic Sam",
			Items: []service.NewItem{item("Fish and chips", 2)}, Fire: []menu.Course{menu.CourseMain}}
	})
	open(2, func() service.NewOrder {
		in := service.NewOrder{Kind: orders.KindTable, Table: "9", Covers: 4}
		for _, dish := range []string{"Beetroot salad", "Ribeye steak", "House burger", "Apple crumble"} {
			in.Items = append(in.Items, item(dish, 2))
		}
		return in
	})
}
