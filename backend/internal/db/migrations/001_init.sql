CREATE TABLE IF NOT EXISTS admin_users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'admin',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    csrf_token TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (user_id) REFERENCES admin_users(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS site_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    brand_name TEXT NOT NULL,
    tagline TEXT NOT NULL,
    hero_title TEXT NOT NULL,
    hero_subtitle TEXT NOT NULL,
    intro_heading TEXT NOT NULL,
    intro_body TEXT NOT NULL,
    cta_heading TEXT NOT NULL,
    cta_button_label TEXT NOT NULL,
    founded_year TEXT NOT NULL DEFAULT '2011',
    phone_primary TEXT NOT NULL,
    phone_secondary TEXT NOT NULL DEFAULT '',
    whatsapp_number TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL,
    maps_embed_url TEXT NOT NULL DEFAULT '',
    maps_link_url TEXT NOT NULL DEFAULT '',
    instagram_url TEXT NOT NULL DEFAULT '',
    facebook_url TEXT NOT NULL DEFAULT '',
    bank_name TEXT NOT NULL DEFAULT 'BCA',
    bank_account_no TEXT NOT NULL DEFAULT '',
    bank_account_holder TEXT NOT NULL DEFAULT '',
    logo_url TEXT NOT NULL DEFAULT '',
    hero_image_url TEXT NOT NULL DEFAULT '',
    seasonal_banner_active INTEGER NOT NULL DEFAULT 0,
    seasonal_banner_text TEXT NOT NULL DEFAULT '',
    seasonal_pricing_active INTEGER NOT NULL DEFAULT 0,
    about_intro TEXT NOT NULL DEFAULT '',
    about_closing TEXT NOT NULL DEFAULT '',
    about_guarantee TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS fleet_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    subtitle TEXT NOT NULL DEFAULT '',
    seats INTEGER NOT NULL DEFAULT 7,
    transmission TEXT NOT NULL DEFAULT 'Matic / Manual',
    year_label TEXT NOT NULL DEFAULT 'Unit Terbaru',
    price_12h INTEGER NOT NULL DEFAULT 0,
    price_24h INTEGER NOT NULL DEFAULT 0,
    seasonal_price_12h INTEGER NOT NULL DEFAULT 0,
    price_note TEXT NOT NULL DEFAULT 'Khusus Dalam Kota',
    includes_text TEXT NOT NULL DEFAULT 'Driver + BBM',
    excludes_text TEXT NOT NULL DEFAULT 'Biaya Parkir',
    image_url TEXT NOT NULL DEFAULT '',
    is_featured INTEGER NOT NULL DEFAULT 0,
    is_active INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS airport_transfers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL,
    route_label TEXT NOT NULL,
    price_one_way INTEGER NOT NULL,
    notes TEXT NOT NULL DEFAULT 'Per sekali jalan (One Way)',
    is_active INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tour_packages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    duration_label TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    includes_json TEXT NOT NULL DEFAULT '[]',
    excludes_json TEXT NOT NULL DEFAULT '[]',
    image_url TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS package_itineraries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    package_id INTEGER NOT NULL,
    day_number INTEGER NOT NULL,
    day_title TEXT NOT NULL,
    items_json TEXT NOT NULL DEFAULT '[]',
    sort_order INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (package_id) REFERENCES tour_packages(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS package_price_tiers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    package_id INTEGER NOT NULL,
    pax_count INTEGER NOT NULL,
    price_per_pax INTEGER NOT NULL,
    label TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (package_id) REFERENCES tour_packages(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS destinations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Wisata Yogyakarta',
    image_url TEXT NOT NULL DEFAULT '',
    is_featured INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS features (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    icon_name TEXT NOT NULL DEFAULT 'shield',
    show_on_home INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS testimonials (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_name TEXT NOT NULL,
    customer_role TEXT NOT NULL DEFAULT '',
    rating INTEGER NOT NULL DEFAULT 5,
    quote TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS leads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_type TEXT NOT NULL DEFAULT 'fleet',
    fleet_id INTEGER,
    package_id INTEGER,
    item_label TEXT NOT NULL DEFAULT '',
    customer_name TEXT NOT NULL,
    customer_phone TEXT NOT NULL,
    travel_date TEXT NOT NULL DEFAULT '',
    duration_label TEXT NOT NULL DEFAULT '',
    pickup_location TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'baru',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (fleet_id) REFERENCES fleet_items(id) ON DELETE SET NULL,
    FOREIGN KEY (package_id) REFERENCES tour_packages(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_leads_created ON leads(created_at DESC);
