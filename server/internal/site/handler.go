package site

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type settingsBody struct {
	ProductName  string    `json:"productName"`
	HeroEyebrow  string    `json:"heroEyebrow"`
	HeroTitle    string    `json:"heroTitle"`
	HeroSubtitle string    `json:"heroSubtitle"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type settingsOutput struct {
	Body settingsBody
}

// RegisterOperations adds the module's public operations to api.
func RegisterOperations(api huma.API, s *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "getSiteSettings", Method: http.MethodGet, Path: "/site-settings",
		Summary: "The site's own words: the product's name and the hero's", Tags: []string{"Site"},
	}, func(ctx context.Context, _ *struct{}) (*settingsOutput, error) {
		st, err := s.Settings(ctx)
		if err != nil {
			return nil, err
		}

		return &settingsOutput{Body: settingsBody(st)}, nil
	})
}

// RegisterAdminOperations adds the module's admin operations to admin.
func RegisterAdminOperations(admin huma.API, s *Service) {
	huma.Register(admin, huma.Operation{
		OperationID: "saveSiteSettings", Method: http.MethodPut, Path: "/site-settings",
		Summary: "Replace the site's own words (\"Cài đặt trang\")",
	}, func(ctx context.Context, in *struct {
		Body struct {
			ProductName  string `json:"productName"  maxLength:"100" minLength:"1"`
			HeroEyebrow  string `json:"heroEyebrow"  maxLength:"100"`
			HeroTitle    string `json:"heroTitle"    maxLength:"200" minLength:"1"`
			HeroSubtitle string `json:"heroSubtitle" maxLength:"500"`
		}
	},
	) (*settingsOutput, error) {
		st, err := s.Save(ctx, Settings{
			ProductName: in.Body.ProductName, HeroEyebrow: in.Body.HeroEyebrow,
			HeroTitle: in.Body.HeroTitle, HeroSubtitle: in.Body.HeroSubtitle,
		})
		if err != nil {
			return nil, err
		}

		return &settingsOutput{Body: settingsBody(st)}, nil
	})
}
