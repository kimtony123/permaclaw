// store.ts – API client for aoStore (products, DApps, Devices)

export interface Product {
  id: string;
  name: string;
  description: string;
  category: string;
  sub_category?: string;
  logo_url?: string;
  website_url?: string;
  product_type: 'Website DApp' | 'Mobile DApp' | 'Device' | 'Project';
  blockchain?: string;
  referral_fee?: number;          // for DApps/Devices
  token_id?: string;               // for Projects
  owner?: string;
  rating?: number;
  reviews_count?: number;
  timestamp?: number;
}

export interface ProductListResponse {
  products: Product[];
}

export interface ProductDetailResponse extends Product {}

export interface InstallRequest {
  product_id: string;
  version?: string;
}

export interface InstallResponse {
  status: string;
  path?: string;
}

// ----- Product endpoints -----

export async function listProducts(type?: string): Promise<Product[]> {
  const url = type ? `/api/store/products?type=${encodeURIComponent(type)}` : '/api/store/products';
  const res = await fetch(url);
  if (!res.ok) throw new Error(`Failed to list products: ${res.status}`);
  const data: ProductListResponse = await res.json();
  return data.products;
}

export async function getProduct(id: string): Promise<Product> {
  const res = await fetch(`/api/store/products/${id}`);
  if (!res.ok) throw new Error(`Failed to get product: ${res.status}`);
  return res.json();
}

export async function createProduct(data: Partial<Product>): Promise<{ id: string }> {
  const res = await fetch('/api/store/products', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error(`Failed to create product: ${res.status}`);
  return res.json();
}

export async function installProduct(req: InstallRequest): Promise<InstallResponse> {
  const res = await fetch('/api/store/install', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  });
  if (!res.ok) throw new Error(`Failed to install product: ${res.status}`);
  return res.json();
}