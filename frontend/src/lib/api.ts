export interface SiteSettings {
  brand_name: string;
  tagline: string;
  hero_title: string;
  hero_subtitle: string;
  intro_heading: string;
  intro_body: string;
  cta_heading: string;
  cta_button_label: string;
  founded_year: string;
  phone_primary: string;
  phone_secondary: string;
  whatsapp_number: string;
  email: string;
  address: string;
  maps_embed_url: string;
  maps_link_url: string;
  instagram_url: string;
  facebook_url: string;
  bank_name: string;
  bank_account_no: string;
  bank_account_holder: string;
  logo_url: string;
  hero_image_url: string;
  seasonal_banner_active: boolean;
  seasonal_banner_text: string;
  seasonal_pricing_active: boolean;
  about_intro: string;
  about_closing: string;
  about_guarantee: string;
}

export interface FleetItem {
  id: number;
  slug: string;
  name: string;
  category: string;
  subtitle: string;
  seats: number;
  transmission: string;
  year_label: string;
  price_12h: number;
  price_24h: number;
  seasonal_price_12h: number;
  effective_price_12h: number;
  is_seasonal_price: boolean;
  price_note: string;
  includes_text: string;
  excludes_text: string;
  image_url: string;
  is_featured: boolean;
  is_active: boolean;
  sort_order: number;
}

export interface AirportTransfer {
  id: number;
  code: string;
  route_label: string;
  price_one_way: number;
  notes: string;
  is_active: boolean;
}

export interface PackageItinerary {
  id: number;
  day_number: number;
  day_title: string;
  items: string[];
}

export interface PackagePriceTier {
  id: number;
  pax_count: number;
  price_per_pax: number;
  label: string;
}

export interface TourPackage {
  id: number;
  slug: string;
  title: string;
  duration_label: string;
  summary: string;
  includes: string[];
  excludes: string[];
  image_url: string;
  is_active: boolean;
  itineraries: PackageItinerary[];
  price_tiers: PackagePriceTier[];
}

export interface Destination {
  id: number;
  name: string;
  category: string;
  image_url: string;
  is_featured: boolean;
}

export interface Feature {
  id: number;
  title: string;
  description: string;
  icon_name: string;
  show_on_home: boolean;
}

export interface Testimonial {
  id: number;
  customer_name: string;
  customer_role: string;
  rating: number;
  quote: string;
}

export interface BootstrapResponse {
  site: SiteSettings;
  fleet: FleetItem[];
  packages: TourPackage[];
  destinations: Destination[];
  features: Feature[];
  testimonials: Testimonial[];
  data_version: string;
}

export interface FleetResponse {
  seasonal_pricing_active: boolean;
  seasonal_banner_text: string;
  items: FleetItem[];
  airport_transfers: AirportTransfer[];
}

const API_BASE = process.env.API_INTERNAL_URL || import.meta.env.API_INTERNAL_URL || 'http://127.0.0.1:8080';

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { Accept: 'application/json' },
  });
  if (!res.ok) {
    throw new Error(`API ${path} failed with HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export const getBootstrap = () => fetchJSON<BootstrapResponse>('/api/v1/bootstrap');
export const getSite = () => fetchJSON<SiteSettings>('/api/v1/site');
export const getFleet = (category = '') =>
  fetchJSON<FleetResponse>(`/api/v1/fleet${category ? `?category=${encodeURIComponent(category)}` : ''}`);
export const getPackages = () => fetchJSON<{ items: TourPackage[] }>('/api/v1/packages');
export const getFeatures = (homeOnly = false) =>
  fetchJSON<{ items: Feature[] }>(`/api/v1/features${homeOnly ? '?home=true' : ''}`);
export const getDestinations = () => fetchJSON<{ items: Destination[] }>('/api/v1/destinations');

export function formatRupiah(amount: number): string {
  return 'Rp ' + Math.round(amount || 0).toLocaleString('id-ID');
}

export function buildWhatsAppURL(waNumber: string, text: string): string {
  const num = (waNumber || '6281329380064').replace(/[^0-9]/g, '');
  return `https://wa.me/${num}?text=${encodeURIComponent(text)}`;
}
