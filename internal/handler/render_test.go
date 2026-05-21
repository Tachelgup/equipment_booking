package handler

import (
	"bytes"
	"html/template"
	"path/filepath"
	"testing"
	"time"

	"equipment-booking/internal/models"
)

func TestTemplatesParse(t *testing.T) {
	templatesDir := filepath.Join("..", "templates")
	layout := filepath.Join(templatesDir, "layouts", "base.html")
	pages := []string{
		"home.html",
		"login.html",
		"register.html",
		"equipment_list.html",
		"equipment_detail.html",
		"my_bookings.html",
		"profile.html",
		"admin_equipment.html",
		"admin_equipment_edit.html",
		"admin_bookings.html",
		"admin_users.html",
	}

	for _, page := range pages {
		t.Run(page, func(t *testing.T) {
			_, err := template.ParseFiles(layout, filepath.Join(templatesDir, "pages", page))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTemplatesExecute(t *testing.T) {
	now := time.Date(2026, 5, 21, 10, 0, 0, 0, time.UTC)
	user := models.User{
		ID:    1,
		Name:  "Admin",
		Email: "admin@test.com",
		Role:  models.RoleAdmin,
	}

	cases := map[string]PageData{
		"home.html": {
			Title: "Главная",
			User:  user,
		},
		"login.html": {
			Title: "Вход",
		},
		"register.html": {
			Title: "Регистрация",
		},
		"equipment_list.html": {
			Title: "Каталог",
			Data: []models.Equipment{{
				ID:              1,
				Name:            "Lenovo ThinkPad #001",
				Description:     "Laptop",
				InventoryNumber: "LT-001",
				Status:          models.EquipmentStatusAvailable,
			}},
		},
		"equipment_detail.html": {
			Title: "Lenovo ThinkPad #001",
			User:  user,
			Data: models.Equipment{
				ID:              1,
				Name:            "Lenovo ThinkPad #001",
				Description:     "Laptop",
				InventoryNumber: "LT-001",
				CategoryID:      1,
				Status:          models.EquipmentStatusAvailable,
			},
		},
		"my_bookings.html": {
			Title: "Мои брони",
			User:  user,
			Data: MyBookingsPageData{
				Bookings: []models.Booking{{
					ID:                       1,
					EquipmentID:              1,
					EquipmentName:            "Lenovo ThinkPad #001",
					EquipmentInventoryNumber: "LT-001",
					StartTime:                now,
					EndTime:                  now.Add(2 * time.Hour),
					Status:                   models.BookingStatusActive,
				}},
				Pagination: BookingPagination{
					Page:  1,
					Limit: 10,
				},
			},
		},
		"profile.html": {
			Title: "Профиль",
			User:  user,
			Data:  user,
		},
		"admin_equipment.html": {
			Title: "Оборудование",
			User:  user,
			Data: AdminEquipmentPageData{
				Categories: []models.EquipmentCategory{{
					ID:   1,
					Name: "laptops",
				}},
				Equipment: []models.Equipment{{
					ID:              1,
					Name:            "Lenovo ThinkPad #001",
					InventoryNumber: "LT-001",
					CategoryID:      1,
					Status:          models.EquipmentStatusAvailable,
				}},
			},
		},
		"admin_equipment_edit.html": {
			Title: "Edit",
			User:  user,
			Data: EquipmentEditPageData{
				Categories: []models.EquipmentCategory{{
					ID:   1,
					Name: "laptops",
				}},
				Equipment: models.Equipment{
					ID:              1,
					Name:            "Lenovo ThinkPad #001",
					Description:     "Laptop",
					InventoryNumber: "LT-001",
					CategoryID:      1,
					Status:          models.EquipmentStatusAvailable,
				},
			},
		},
		"admin_bookings.html": {
			Title: "Все брони",
			User:  user,
			Data: AdminBookingsPageData{
				Bookings: []models.Booking{{
					ID:                       1,
					UserID:                   1,
					UserName:                 "Admin",
					UserEmail:                "admin@test.com",
					EquipmentID:              1,
					EquipmentName:            "Lenovo ThinkPad #001",
					EquipmentInventoryNumber: "LT-001",
					StartTime:                now,
					EndTime:                  now.Add(2 * time.Hour),
					Status:                   models.BookingStatusActive,
				}},
				Filter: BookingFilterForm{
					Status: "active",
				},
				Pagination: BookingPagination{
					Page:  1,
					Limit: 10,
				},
			},
		},
		"admin_users.html": {
			Title: "Пользователи",
			User:  user,
			Data: []UserResponse{{
				ID:        1,
				Name:      "Admin",
				Email:     "admin@test.com",
				Role:      models.RoleAdmin,
				CreatedAt: now,
			}},
		},
	}

	for page, data := range cases {
		t.Run(page, func(t *testing.T) {
			tmpl := parseTemplate(t, page)
			var output bytes.Buffer
			if err := tmpl.ExecuteTemplate(&output, "base", data); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func parseTemplate(t *testing.T, page string) *template.Template {
	t.Helper()

	templatesDir := filepath.Join("..", "templates")
	tmpl, err := template.ParseFiles(
		filepath.Join(templatesDir, "layouts", "base.html"),
		filepath.Join(templatesDir, "pages", page),
	)
	if err != nil {
		t.Fatal(err)
	}
	return tmpl
}
