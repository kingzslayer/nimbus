import type { SkyPlace } from "./state";

export const CURATED_CITIES: SkyPlace[] = [
  { name: "Reykjavík", country: "Iceland", lat: 64.1466, lon: -21.9426, timezone: "Atlantic/Reykjavik" },
  { name: "Kyoto", country: "Japan", lat: 35.0116, lon: 135.7681, timezone: "Asia/Tokyo" },
  { name: "Chennai", country: "India", lat: 13.0827, lon: 80.2707, timezone: "Asia/Kolkata" },
  { name: "Lisbon", country: "Portugal", lat: 38.7223, lon: -9.1393, timezone: "Europe/Lisbon" },
  { name: "Seattle", country: "United States", lat: 47.6062, lon: -122.3321, timezone: "America/Los_Angeles" },
  { name: "Cape Town", country: "South Africa", lat: -33.9249, lon: 18.4241, timezone: "Africa/Johannesburg" },
  { name: "Queenstown", country: "New Zealand", lat: -45.0312, lon: 168.6626, timezone: "Pacific/Auckland" },
  { name: "Marrakesh", country: "Morocco", lat: 31.6295, lon: -7.9811, timezone: "Africa/Casablanca" },
  { name: "Zürich", country: "Switzerland", lat: 47.3769, lon: 8.5417, timezone: "Europe/Zurich" },
  { name: "Rio de Janeiro", country: "Brazil", lat: -22.9068, lon: -43.1729, timezone: "America/Sao_Paulo" },
  { name: "Oslo", country: "Norway", lat: 59.9139, lon: 10.7522, timezone: "Europe/Oslo" },
  { name: "Singapore", country: "Singapore", lat: 1.3521, lon: 103.8198, timezone: "Asia/Singapore" },
  { name: "Edinburgh", country: "Scotland", lat: 55.9533, lon: -3.1883, timezone: "Europe/London" },
  { name: "Jaipur", country: "India", lat: 26.9124, lon: 75.7873, timezone: "Asia/Kolkata" },
];

export const DEFAULT_CITY = CURATED_CITIES[1];

export function randomCity(): SkyPlace {
  return CURATED_CITIES[Math.floor(Math.random() * CURATED_CITIES.length)];
}
