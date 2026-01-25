const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

export interface Wallet {
  id: string;
  customer_id: string;
  available_balance: number;
  held_balance: number;
  currency: string;
  status: string;
}

export interface CreateWalletRequest {
  customer_id: string;
  currency: string;
}

export interface Charge {
  id: string;
  wallet_id: string;
  amount: number;
  status: string;
  method: string;
  created_at: string;
}

export interface Payment {
  id: string;
  wallet_id: string;
  merchant_id: string;
  amount: number;
  status: string;
  created_at: string;
}

class ApiClient {
  private async request<T>(endpoint: string, options?: RequestInit): Promise<T> {
    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        ...options?.headers,
      },
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Request failed' }));
      throw new Error(error.error || `HTTP error! status: ${response.status}`);
    }

    return response.json();
  }

  async createWallet(data: CreateWalletRequest): Promise<Wallet> {
    return this.request<Wallet>('/wallets', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async getWallet(id: string): Promise<Wallet> {
    return this.request<Wallet>(`/wallets/${id}`);
  }

  async getWalletBalance(id: string): Promise<{
    wallet_id: string;
    available_balance: number;
    held_balance: number;
    total_balance: number;
    currency: string;
  }> {
    return this.request(`/wallets/${id}/balance`);
  }

  async initiateCharge(data: {
    wallet_id: string;
    amount: number;
    method: string;
    idempotency_key: string;
  }): Promise<Charge> {
    return this.request<Charge>('/charges', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async createPayment(data: {
    wallet_id: string;
    merchant_id: string;
    amount: number;
    idempotency_key: string;
    reference_id: string;
    description: string;
  }): Promise<Payment> {
    return this.request<Payment>('/payments', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }
}

export const apiClient = new ApiClient();