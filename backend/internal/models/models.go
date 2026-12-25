package models

type AdminUser struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	CreatedAt    string `json:"created_at"`
}

type Session struct {
	ID        string
	UserID    int
	CSRFToken string
	ExpiresAt string
	User      AdminUser
}

type SiteSettings struct {
	ID                    int    `json:"id"`
	BrandName             string `json:"brand_name"`
	Tagline               string `json:"tagline"`
	HeroTitle             string `json:"hero_title"`
	HeroSubtitle          string `json:"hero_subtitle"`
	IntroHeading          string `json:"intro_heading"`
	IntroBody             string `json:"intro_body"`
	CTAHeading            string `json:"cta_heading"`
	CTAButtonLabel        string `json:"cta_button_label"`
	FoundedYear           string `json:"founded_year"`
	PhonePrimary          string `json:"phone_primary"`
	PhoneSecondary        string `json:"phone_secondary"`
	WhatsAppNumber        string `json:"whatsapp_number"`
	Email                 string `json:"email"`
	Address               string `json:"address"`
	MapsEmbedURL          string `json:"maps_embed_url"`
	MapsLinkURL           string `json:"maps_link_url"`
	InstagramURL          string `json:"instagram_url"`
	FacebookURL           string `json:"facebook_url"`
	BankName              string `json:"bank_name"`
	BankAccountNo         string `json:"bank_account_no"`
	BankAccountHolder     string `json:"bank_account_holder"`
	LogoURL               string `json:"logo_url"`
	HeroImageURL          string `json:"hero_image_url"`
	SeasonalBannerActive  bool   `json:"seasonal_banner_active"`
	SeasonalBannerText    string `json:"seasonal_banner_text"`
	SeasonalPricingActive bool   `json:"seasonal_pricing_active"`
	AboutIntro            string `json:"about_intro"`
	AboutClosing          string `json:"about_closing"`
	AboutGuarantee        string `json:"about_guarantee"`
	UpdatedAt             string `json:"updated_at"`
}

type FleetItem struct {
	ID               int    `json:"id"`
	Slug             string `json:"slug"`
	Name             string `json:"name"`
	Category         string `json:"category"`
	Subtitle         string `json:"subtitle"`
	Seats            int    `json:"seats"`
	Transmission     string `json:"transmission"`
	YearLabel        string `json:"year_label"`
	Price12H         int    `json:"price_12h"`
	Price24H         int    `json:"price_24h"`
	SeasonalPrice12H int    `json:"seasonal_price_12h"`
	EffectivePrice12H int   `json:"effective_price_12h"`
	IsSeasonalPrice  bool   `json:"is_seasonal_price"`
	PriceNote        string `json:"price_note"`
	IncludesText     string `json:"includes_text"`
	ExcludesText     string `json:"excludes_text"`
	ImageURL         string `json:"image_url"`
	IsFeatured       bool   `json:"is_featured"`
	IsActive         bool   `json:"is_active"`
	SortOrder        int    `json:"sort_order"`
	UpdatedAt        string `json:"updated_at"`
}

type AirportTransfer struct {
	ID          int    `json:"id"`
	Code        string `json:"code"`
	RouteLabel  string `json:"route_label"`
	PriceOneWay int    `json:"price_one_way"`
	Notes       string `json:"notes"`
	IsActive    bool   `json:"is_active"`
	SortOrder   int    `json:"sort_order"`
}

type PackageItinerary struct {
	ID        int      `json:"id"`
	PackageID int      `json:"package_id"`
	DayNumber int      `json:"day_number"`
	DayTitle  string   `json:"day_title"`
	Items     []string `json:"items"`
	SortOrder int      `json:"sort_order"`
}

type PackagePriceTier struct {
	ID          int    `json:"id"`
	PackageID   int    `json:"package_id"`
	PaxCount    int    `json:"pax_count"`
	PricePerPax int    `json:"price_per_pax"`
	Label       string `json:"label"`
	SortOrder   int    `json:"sort_order"`
}

type TourPackage struct {
	ID            int                `json:"id"`
	Slug          string             `json:"slug"`
	Title         string             `json:"title"`
	DurationLabel string             `json:"duration_label"`
	Summary       string             `json:"summary"`
	Includes      []string           `json:"includes"`
	Excludes      []string           `json:"excludes"`
	ImageURL      string             `json:"image_url"`
	IsActive      bool               `json:"is_active"`
	SortOrder     int                `json:"sort_order"`
	UpdatedAt     string             `json:"updated_at"`
	Itineraries   []PackageItinerary `json:"itineraries"`
	PriceTiers    []PackagePriceTier `json:"price_tiers"`
}

type Destination struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	ImageURL   string `json:"image_url"`
	IsFeatured bool   `json:"is_featured"`
	SortOrder  int    `json:"sort_order"`
}

type Feature struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	IconName    string `json:"icon_name"`
	ShowOnHome  bool   `json:"show_on_home"`
	SortOrder   int    `json:"sort_order"`
}

type Testimonial struct {
	ID           int    `json:"id"`
	CustomerName string `json:"customer_name"`
	CustomerRole string `json:"customer_role"`
	Rating       int    `json:"rating"`
	Quote        string `json:"quote"`
	IsActive     bool   `json:"is_active"`
	SortOrder    int    `json:"sort_order"`
}

type Lead struct {
	ID             int    `json:"id"`
	SourceType     string `json:"source_type"`
	FleetID        *int   `json:"fleet_id"`
	PackageID      *int   `json:"package_id"`
	ItemLabel      string `json:"item_label"`
	CustomerName   string `json:"customer_name"`
	CustomerPhone  string `json:"customer_phone"`
	TravelDate     string `json:"travel_date"`
	DurationLabel  string `json:"duration_label"`
	PickupLocation string `json:"pickup_location"`
	Notes          string `json:"notes"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

type DashboardStats struct {
	ActiveFleet    int
	TotalFleet     int
	ActivePackages int
	TotalPackages  int
	LeadsLast7Days int
	TotalLeads     int
	SeasonalActive bool
}

type BootstrapResponse struct {
	Site         SiteSettings  `json:"site"`
	Fleet        []FleetItem   `json:"fleet"`
	Packages     []TourPackage `json:"packages"`
	Destinations []Destination `json:"destinations"`
	Features     []Feature     `json:"features"`
	Testimonials []Testimonial `json:"testimonials"`
	DataVersion  string        `json:"data_version"`
}
