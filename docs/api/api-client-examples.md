# MAAGI Financial API - Client Integration Examples

## Overview

This document provides practical examples for integrating with the MAAGI Financial API from various client environments, including JavaScript/TypeScript, React, React Native, and server-side integrations.

## Base Configuration

### JavaScript/TypeScript Client Class

```typescript
// api-client.ts
interface APIConfig {
  baseURL: string;
  accessToken?: string;
}

interface Money {
  amount: number;
  currency: string;
}

class MaagiFinancialAPI {
  private config: APIConfig;
  private accessToken: string | null = null;

  constructor(config: APIConfig) {
    this.config = config;
    this.accessToken = config.accessToken || null;
  }

  setAccessToken(token: string) {
    this.accessToken = token;
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const url = `${this.config.baseURL}${endpoint}`;
    
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.headers,
    };
    
    if (this.accessToken) {
      headers.Authorization = `Bearer ${this.accessToken}`;
    }
    
    const response = await fetch(url, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(`API Error: ${response.status} - ${error.message || response.statusText}`);
    }

    return response.json();
  }

  // Authentication methods
  async login(email: string, password: string): Promise<AuthResponse> {
    const response = await this.request<AuthResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    
    // Automatically set the access token after login
    this.setAccessToken(response.access_token);
    return response;
  }

  async logout(): Promise<void> {
    await this.request<void>('/api/v1/auth/logout', {
      method: 'POST',
    });
    this.accessToken = null;
  }

  // Invoice methods
  async createInvoice(invoiceData: CreateInvoiceRequest): Promise<Invoice> {
    return this.request<Invoice>('/api/v1/invoices', {
      method: 'POST',
      body: JSON.stringify(invoiceData),
    });
  }

  async getInvoices(params?: InvoiceListParams): Promise<PaginatedResponse<Invoice>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.limit) searchParams.set('limit', params.limit.toString());
    if (params?.status) searchParams.set('status', params.status);

    return this.request<PaginatedResponse<Invoice>>(
      `/api/v1/invoices?${searchParams.toString()}`
    );
  }

  async getInvoice(id: string): Promise<Invoice> {
    return this.request<Invoice>(`/api/v1/invoices/${id}`);
  }

  async markInvoicePaid(id: string, paymentData: MarkPaidRequest): Promise<Invoice> {
    return this.request<Invoice>(`/api/v1/invoices/${id}/mark-paid`, {
      method: 'POST',
      body: JSON.stringify(paymentData),
    });
  }

  async getInvoiceStats(params?: DateRangeParams): Promise<InvoiceStats> {
    const searchParams = new URLSearchParams();
    if (params?.from) searchParams.set('from', params.from);
    if (params?.to) searchParams.set('to', params.to);

    return this.request<InvoiceStats>(`/api/v1/invoices/stats?${searchParams.toString()}`);
  }

  // Payment methods
  async initiatePayment(paymentData: CreatePaymentRequest): Promise<Payment> {
    return this.request<Payment>('/api/v1/payments', {
      method: 'POST',
      body: JSON.stringify(paymentData),
    });
  }

  async getPayments(params?: PaymentListParams): Promise<PaginatedResponse<Payment>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.limit) searchParams.set('limit', params.limit.toString());
    if (params?.status) searchParams.set('status', params.status);
    if (params?.method) searchParams.set('method', params.method);

    return this.request<PaginatedResponse<Payment>>(
      `/api/v1/payments?${searchParams.toString()}`
    );
  }

  async getPayment(id: string): Promise<Payment> {
    return this.request<Payment>(`/api/v1/payments/${id}`);
  }

  async refundPayment(id: string, refundData: RefundRequest): Promise<Payment> {
    return this.request<Payment>(`/api/v1/payments/${id}/refund`, {
      method: 'POST',
      body: JSON.stringify(refundData),
    });
  }

  async getPaymentStats(params?: DateRangeParams): Promise<PaymentStats> {
    const searchParams = new URLSearchParams();
    if (params?.from) searchParams.set('from', params.from);
    if (params?.to) searchParams.set('to', params.to);

    return this.request<PaymentStats>(`/api/v1/payments/stats?${searchParams.toString()}`);
  }

  // Revenue methods
  async createRevenue(revenueData: CreateRevenueRequest): Promise<Revenue> {
    return this.request<Revenue>('/api/v1/revenue', {
      method: 'POST',
      body: JSON.stringify(revenueData),
    });
  }

  async getRevenueStats(params?: RevenueStatsParams): Promise<RevenueStats> {
    const searchParams = new URLSearchParams();
    if (params?.from) searchParams.set('from', params.from);
    if (params?.to) searchParams.set('to', params.to);
    if (params?.period) searchParams.set('period', params.period);

    return this.request<RevenueStats>(`/api/v1/revenue/stats?${searchParams.toString()}`);
  }

  // Reporting methods
  async getFinancialSummary(params: DateRangeParams): Promise<FinancialSummary> {
    const searchParams = new URLSearchParams();
    searchParams.set('from', params.from);
    searchParams.set('to', params.to);

    return this.request<FinancialSummary>(
      `/api/v1/reporting/financial-summary?${searchParams.toString()}`
    );
  }

  async getAgentPerformance(params: AgentPerformanceParams): Promise<AgentPerformanceResponse> {
    const searchParams = new URLSearchParams();
    searchParams.set('from', params.from);
    searchParams.set('to', params.to);
    if (params.top) searchParams.set('top', params.top.toString());

    return this.request<AgentPerformanceResponse>(
      `/api/v1/reporting/agent-performance?${searchParams.toString()}`
    );
  }
}

// Export singleton instance
export const maagiAPI = new MaagiFinancialAPI({
  baseURL: process.env.REACT_APP_API_URL || 'http://localhost:8080',
});
```

### Type Definitions

```typescript
// types.ts
interface AuthResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: {
    id: string;
    email: string;
    tenant_id: string;
    first_name: string;
    last_name: string;
    role: string;
  };
}
interface CreateInvoiceRequest {
  invoice_number: string;
  client_id: string;
  amount: Money;
  due_date: string;
  description: string;
  items: InvoiceItem[];
}

interface InvoiceItem {
  description: string;
  quantity: number;
  unit_price: Money;
}

interface Invoice {
  id: string;
  invoice_number: string;
  client_id: string;
  amount: Money;
  paid_amount?: Money;
  outstanding_amount?: Money;
  due_date: string;
  status: 'draft' | 'sent' | 'paid' | 'partial_paid' | 'overdue' | 'cancelled';
  description: string;
  items: InvoiceItem[];
  created_at: string;
  updated_at: string;
}

interface CreatePaymentRequest {
  payer_id: string;
  payee_id: string;
  amount: Money;
  payment_method: 'mobile_money' | 'bank_transfer' | 'cash' | 'check' | 'card';
  description: string;
  invoice_id?: string;
  metadata?: Record<string, any>;
}

interface Payment {
  id: string;
  payer_id: string;
  payee_id: string;
  amount: Money;
  payment_method: string;
  status: 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled' | 'refunded';
  description: string;
  invoice_id?: string;
  external_reference?: string;
  metadata?: Record<string, any>;
  created_at: string;
  updated_at: string;
}

interface CreateRevenueRequest {
  amount: Money;
  source: string;
  description: string;
  property_id?: string;
  recognized_date: string;
  category: string;
}

interface Revenue {
  id: string;
  amount: Money;
  source: string;
  description: string;
  property_id?: string;
  recognized_date: string;
  category: string;
  created_at: string;
  updated_at: string;
}

interface PaginatedResponse<T> {
  data: T[];
  pagination: {
    page: number;
    limit: number;
    total: number;
    total_pages: number;
    has_next: boolean;
    has_prev: boolean;
  };
}

interface DateRangeParams {
  from: string;
  to: string;
}

interface InvoiceListParams {
  page?: number;
  limit?: number;
  status?: string;
}

interface PaymentListParams {
  page?: number;
  limit?: number;
  status?: string;
  method?: string;
}

interface RevenueStatsParams extends DateRangeParams {
  period?: string;
}

interface AgentPerformanceParams extends DateRangeParams {
  top?: number;
}

interface InvoiceStats {
  total_invoices: number;
  total_amount: Money;
  paid_amount: Money;
  outstanding_amount: Money;
  overdue_count: number;
  average_amount: Money;
}

interface PaymentStats {
  total_payments: number;
  total_amount: Money;
  completed_amount: Money;
  pending_amount: Money;
  failed_count: number;
  success_rate: number;
}

interface RevenueStats {
  total_revenue: Money;
  period_growth: number;
  monthly_breakdown: MonthlyRevenue[];
  top_sources: SourceRevenue[];
}

interface FinancialSummary {
  summary: {
    total_revenue: Money;
    total_expenses: Money;
    net_profit: Money;
    profit_margin: number;
  };
  key_metrics: {
    active_properties: number;
    completed_transactions: number;
    commission_earned: Money;
    outstanding_invoices: Money;
  };
}
```

## React Integration Examples

### Invoice Management Component

```tsx
// InvoiceManager.tsx
import React, { useState, useEffect } from 'react';
import { maagiAPI } from '../api/api-client';
import type { Invoice, CreateInvoiceRequest, InvoiceStats, AuthResponse } from '../types/api';

interface InvoiceManagerProps {
  clientId: string;
}

const InvoiceManager: React.FC<InvoiceManagerProps> = ({ clientId }) => {
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [stats, setStats] = useState<InvoiceStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [user, setUser] = useState<AuthResponse['user'] | null>(null);
  const [loginForm, setLoginForm] = useState({ email: '', password: '' });

  // Load data after authentication
  useEffect(() => {
    if (user) {
      loadInvoices();
      loadStats();
    }
  }, [user]);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      setLoading(true);
      const authResponse = await maagiAPI.login(loginForm.email, loginForm.password);
      setUser(authResponse.user);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed');
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = async () => {
    try {
      await maagiAPI.logout();
      setUser(null);
      setInvoices([]);
      setStats(null);
    } catch (err) {
      console.error('Logout error:', err);
    }
  };

  const loadInvoices = async () => {
    try {
      setLoading(true);
      const response = await maagiAPI.getInvoices({ limit: 50 });
      setInvoices(response.data);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load invoices');
    } finally {
      setLoading(false);
    }
  };

  const loadStats = async () => {
    try {
      const currentYear = new Date().getFullYear();
      const stats = await maagiAPI.getInvoiceStats({
        from: `${currentYear}-01-01`,
        to: `${currentYear}-12-31`,
      });
      setStats(stats);
    } catch (err) {
      console.error('Failed to load invoice stats:', err);
    }
  };

  const createInvoice = async (invoiceData: Omit<CreateInvoiceRequest, 'client_id'>) => {
    try {
      setLoading(true);
      const newInvoice = await maagiAPI.createInvoice({
        ...invoiceData,
        client_id: clientId,
      });
      setInvoices(prev => [newInvoice, ...prev]);
      await loadStats(); // Refresh stats
      return newInvoice;
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create invoice');
      throw err;
    } finally {
      setLoading(false);
    }
  };

  const markInvoicePaid = async (invoiceId: string, paymentData: {
    payment_method: string;
    payment_reference: string;
    paid_amount: { amount: number; currency: string };
  }) => {
    try {
      setLoading(true);
      const updatedInvoice = await maagiAPI.markInvoicePaid(invoiceId, paymentData);
      setInvoices(prev => 
        prev.map(invoice => invoice.id === invoiceId ? updatedInvoice : invoice)
      );
      await loadStats(); // Refresh stats
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to mark invoice as paid');
    } finally {
      setLoading(false);
    }
  };

  const formatCurrency = (amount: { amount: number; currency: string }) => {
    return new Intl.NumberFormat('fr-ML', {
      style: 'currency',
      currency: amount.currency,
    }).format(amount.amount / 100); // Convert from cents
  };

  // Show login form if not authenticated
  if (!user) {
    return (
      <div className="login-container">
        <form onSubmit={handleLogin} className="login-form">
          <h2>Login to MAAGI Financial API</h2>
          <div className="form-group">
            <label>Email:</label>
            <input
              type="email"
              value={loginForm.email}
              onChange={(e) => setLoginForm({ ...loginForm, email: e.target.value })}
              required
            />
          </div>
          <div className="form-group">
            <label>Password:</label>
            <input
              type="password"
              value={loginForm.password}
              onChange={(e) => setLoginForm({ ...loginForm, password: e.target.value })}
              required
            />
          </div>
          <button type="submit" disabled={loading}>
            {loading ? 'Logging in...' : 'Login'}
          </button>
          {error && <div className="error">{error}</div>}
        </form>
      </div>
    );
  }

  if (loading && invoices.length === 0) {
    return <div className="loading">Loading invoices...</div>;
  }

  return (
    <div className="invoice-manager">
      <div className="header">
        <h2>Invoice Management</h2>
        <div className="header-actions">
          <span>Welcome, {user.first_name}!</span>
          <button onClick={() => setShowCreateForm(true)} disabled={loading}>
            Create New Invoice
          </button>
          <button onClick={handleLogout}>Logout</button>
        </div>
      </div>

      {error && (
        <div className="error-message">
          {error}
          <button onClick={() => setError(null)}>×</button>
        </div>
      )}

      {stats && (
        <div className="stats-grid">
          <div className="stat-card">
            <h3>Total Invoices</h3>
            <p>{stats.total_invoices}</p>
          </div>
          <div className="stat-card">
            <h3>Total Amount</h3>
            <p>{formatCurrency(stats.total_amount)}</p>
          </div>
          <div className="stat-card">
            <h3>Outstanding</h3>
            <p>{formatCurrency(stats.outstanding_amount)}</p>
          </div>
          <div className="stat-card">
            <h3>Overdue</h3>
            <p>{stats.overdue_count} invoices</p>
          </div>
        </div>
      )}

      <div className="invoices-list">
        {invoices.map(invoice => (
          <div key={invoice.id} className={`invoice-card ${invoice.status}`}>
            <div className="invoice-header">
              <h3>{invoice.invoice_number}</h3>
              <span className={`status ${invoice.status}`}>{invoice.status}</span>
            </div>
            <div className="invoice-details">
              <p><strong>Amount:</strong> {formatCurrency(invoice.amount)}</p>
              <p><strong>Due Date:</strong> {new Date(invoice.due_date).toLocaleDateString()}</p>
              <p><strong>Description:</strong> {invoice.description}</p>
            </div>
            <div className="invoice-actions">
              {invoice.status === 'sent' && (
                <button
                  onClick={() => markInvoicePaid(invoice.id, {
                    payment_method: 'mobile_money',
                    payment_reference: `PAY-${Date.now()}`,
                    paid_amount: invoice.amount,
                  })}
                  disabled={loading}
                >
                  Mark as Paid
                </button>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default InvoiceManager;
```

### Payment Processing Component

```tsx
// PaymentProcessor.tsx
import React, { useState } from 'react';
import { maagiAPI } from '../api/api-client';
import type { Payment, CreatePaymentRequest } from '../types/api';

interface PaymentProcessorProps {
  invoiceId?: string;
  amount: { amount: number; currency: string };
  onSuccess?: (payment: Payment) => void;
  onError?: (error: string) => void;
}

const PaymentProcessor: React.FC<PaymentProcessorProps> = ({
  invoiceId,
  amount,
  onSuccess,
  onError,
}) => {
  const [processing, setProcessing] = useState(false);
  const [selectedMethod, setSelectedMethod] = useState<string>('mobile_money');
  const [phoneNumber, setPhoneNumber] = useState('');
  const [provider, setProvider] = useState('orange_money');

  const processPayment = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!phoneNumber && selectedMethod === 'mobile_money') {
      onError?.('Phone number is required for mobile money payments');
      return;
    }

    try {
      setProcessing(true);

      const paymentData: CreatePaymentRequest = {
        payer_id: '550e8400-e29b-41d4-a716-446655440002', // Current user
        payee_id: '550e8400-e29b-41d4-a716-446655440003', // Payee (from invoice or form)
        amount,
        payment_method: selectedMethod as any,
        description: invoiceId ? `Payment for invoice ${invoiceId}` : 'Direct payment',
        invoice_id: invoiceId,
        metadata: {
          phone_number: phoneNumber,
          provider,
        },
      };

      const payment = await maagiAPI.initiatePayment(paymentData);
      onSuccess?.(payment);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Payment failed');
    } finally {
      setProcessing(false);
    }
  };

  const formatCurrency = (amount: { amount: number; currency: string }) => {
    return new Intl.NumberFormat('fr-ML', {
      style: 'currency',
      currency: amount.currency,
    }).format(amount.amount / 100);
  };

  return (
    <div className="payment-processor">
      <div className="payment-summary">
        <h3>Payment Summary</h3>
        <p><strong>Amount:</strong> {formatCurrency(amount)}</p>
        {invoiceId && <p><strong>Invoice:</strong> {invoiceId}</p>}
      </div>

      <form onSubmit={processPayment} className="payment-form">
        <div className="form-group">
          <label>Payment Method</label>
          <select
            value={selectedMethod}
            onChange={(e) => setSelectedMethod(e.target.value)}
            required
          >
            <option value="mobile_money">Mobile Money</option>
            <option value="bank_transfer">Bank Transfer</option>
            <option value="card">Credit/Debit Card</option>
            <option value="cash">Cash</option>
          </select>
        </div>

        {selectedMethod === 'mobile_money' && (
          <>
            <div className="form-group">
              <label>Provider</label>
              <select
                value={provider}
                onChange={(e) => setProvider(e.target.value)}
                required
              >
                <option value="orange_money">Orange Money</option>
                <option value="mtn_money">MTN Mobile Money</option>
                <option value="wave">Wave</option>
              </select>
            </div>

            <div className="form-group">
              <label>Phone Number</label>
              <input
                type="tel"
                value={phoneNumber}
                onChange={(e) => setPhoneNumber(e.target.value)}
                placeholder="+223XXXXXXXX"
                required
              />
            </div>
          </>
        )}

        <button
          type="submit"
          disabled={processing}
          className="process-payment-btn"
        >
          {processing ? 'Processing...' : `Pay ${formatCurrency(amount)}`}
        </button>
      </form>
    </div>
  );
};

export default PaymentProcessor;
```

## React Native Integration

### React Native API Service

```typescript
// services/MaagiAPIService.ts
import AsyncStorage from '@react-native-async-storage/async-storage';
import { Alert } from 'react-native';

class MaagiAPIService {
  private baseURL: string;
  private accessToken: string | null = null;

  constructor() {
    this.baseURL = 'http://localhost:8080'; // Configure for your environment
    this.initializeAuth();
  }

  private async initializeAuth() {
    try {
      const token = await AsyncStorage.getItem('@maagi_access_token');
      if (token) {
        this.accessToken = token;
      }
    } catch (error) {
      console.error('Error loading access token:', error);
    }
  }

  async setAccessToken(token: string) {
    this.accessToken = token;
    try {
      await AsyncStorage.setItem('@maagi_access_token', token);
    } catch (error) {
      console.error('Error saving access token:', error);
    }
  }

  async clearAccessToken() {
    this.accessToken = null;
    try {
      await AsyncStorage.removeItem('@maagi_access_token');
    } catch (error) {
      console.error('Error clearing access token:', error);
    }
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    try {
      const headers: Record<string, string> = {
        'Content-Type': 'application/json',
        ...options.headers,
      };
      
      if (this.accessToken) {
        headers.Authorization = `Bearer ${this.accessToken}`;
      }
      
      const response = await fetch(`${this.baseURL}${endpoint}`, {
        ...options,
        headers,
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || `HTTP ${response.status}: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      if (error instanceof TypeError && error.message.includes('Network')) {
        throw new Error('Network error. Please check your internet connection.');
      }
      throw error;
    }
  }

  async login(email: string, password: string): Promise<AuthResponse> {
    const response = await this.request<AuthResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    
    await this.setAccessToken(response.access_token);
    return response;
  }

  async logout(): Promise<void> {
    try {
      await this.request<void>('/api/v1/auth/logout', {
        method: 'POST',
      });
    } finally {
      await this.clearAccessToken();
    }
  }

  async createInvoice(invoiceData: CreateInvoiceRequest): Promise<Invoice> {
    return this.request<Invoice>('/api/v1/invoices', {
      method: 'POST',
      body: JSON.stringify(invoiceData),
    });
  }

  async initiatePayment(paymentData: CreatePaymentRequest): Promise<Payment> {
    return this.request<Payment>('/api/v1/payments', {
      method: 'POST',
      body: JSON.stringify(paymentData),
    });
  }

  async getFinancialSummary(from: string, to: string): Promise<FinancialSummary> {
    return this.request<FinancialSummary>(
      `/api/v1/reporting/financial-summary?from=${from}&to=${to}`
    );
  }

  // Cache management for offline support
  async cacheData(key: string, data: any): Promise<void> {
    try {
      await AsyncStorage.setItem(`@maagi_${key}`, JSON.stringify(data));
    } catch (error) {
      console.error('Error caching data:', error);
    }
  }

  async getCachedData<T>(key: string): Promise<T | null> {
    try {
      const cached = await AsyncStorage.getItem(`@maagi_${key}`);
      return cached ? JSON.parse(cached) : null;
    } catch (error) {
      console.error('Error retrieving cached data:', error);
      return null;
    }
  }
}

export const maagiAPIService = new MaagiAPIService();
```

### React Native Payment Screen

```tsx
// screens/PaymentScreen.tsx
import React, { useState, useEffect } from 'react';
import {
  View,
  Text,
  StyleSheet,
  TouchableOpacity,
  TextInput,
  Alert,
  ActivityIndicator,
  ScrollView,
} from 'react-native';
import { maagiAPIService } from '../services/MaagiAPIService';
import type { Payment } from '../types/api';

interface PaymentScreenProps {
  route: {
    params: {
      invoiceId: string;
      amount: { amount: number; currency: string };
    };
  };
  navigation: any;
}

const PaymentScreen: React.FC<PaymentScreenProps> = ({ route, navigation }) => {
  const { invoiceId, amount } = route.params;
  const [selectedMethod, setSelectedMethod] = useState('mobile_money');
  const [phoneNumber, setPhoneNumber] = useState('');
  const [provider, setProvider] = useState('orange_money');
  const [processing, setProcessing] = useState(false);

  const paymentMethods = [
    { id: 'mobile_money', name: 'Mobile Money', icon: '📱' },
    { id: 'bank_transfer', name: 'Bank Transfer', icon: '🏦' },
    { id: 'cash', name: 'Cash Payment', icon: '💵' },
  ];

  const providers = [
    { id: 'orange_money', name: 'Orange Money', color: '#ff7900' },
    { id: 'mtn_money', name: 'MTN Mobile Money', color: '#ffcc00' },
    { id: 'wave', name: 'Wave', color: '#0066cc' },
  ];

  const formatCurrency = (money: { amount: number; currency: string }) => {
    return new Intl.NumberFormat('fr-ML', {
      style: 'currency',
      currency: money.currency,
    }).format(money.amount / 100);
  };

  const validatePhoneNumber = (phone: string) => {
    const malianPhoneRegex = /^\+223[67]\d{7}$/;
    return malianPhoneRegex.test(phone);
  };

  const processPayment = async () => {
    if (selectedMethod === 'mobile_money') {
      if (!phoneNumber) {
        Alert.alert('Error', 'Please enter your phone number');
        return;
      }
      if (!validatePhoneNumber(phoneNumber)) {
        Alert.alert('Error', 'Please enter a valid Malian phone number (+223XXXXXXXX)');
        return;
      }
    }

    try {
      setProcessing(true);

      const paymentData = {
        payer_id: '550e8400-e29b-41d4-a716-446655440002',
        payee_id: '550e8400-e29b-41d4-a716-446655440003',
        amount,
        payment_method: selectedMethod as any,
        description: `Payment for invoice ${invoiceId}`,
        invoice_id: invoiceId,
        metadata: {
          phone_number: phoneNumber,
          provider,
        },
      };

      const payment = await maagiAPIService.initiatePayment(paymentData);
      
      Alert.alert(
        'Payment Initiated',
        `Your payment of ${formatCurrency(amount)} has been initiated. Reference: ${payment.id}`,
        [
          {
            text: 'OK',
            onPress: () => navigation.goBack(),
          },
        ]
      );
    } catch (error) {
      Alert.alert('Payment Failed', error instanceof Error ? error.message : 'Unknown error');
    } finally {
      setProcessing(false);
    }
  };

  return (
    <ScrollView style={styles.container}>
      <View style={styles.header}>
        <Text style={styles.title}>Make Payment</Text>
        <View style={styles.amountCard}>
          <Text style={styles.amountLabel}>Amount to Pay</Text>
          <Text style={styles.amountValue}>{formatCurrency(amount)}</Text>
          <Text style={styles.invoiceId}>Invoice: {invoiceId}</Text>
        </View>
      </View>

      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Payment Method</Text>
        {paymentMethods.map((method) => (
          <TouchableOpacity
            key={method.id}
            style={[
              styles.methodCard,
              selectedMethod === method.id && styles.selectedMethodCard,
            ]}
            onPress={() => setSelectedMethod(method.id)}
          >
            <Text style={styles.methodIcon}>{method.icon}</Text>
            <Text style={styles.methodName}>{method.name}</Text>
            {selectedMethod === method.id && (
              <Text style={styles.checkmark}>✓</Text>
            )}
          </TouchableOpacity>
        ))}
      </View>

      {selectedMethod === 'mobile_money' && (
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>Mobile Money Provider</Text>
          {providers.map((providerOption) => (
            <TouchableOpacity
              key={providerOption.id}
              style={[
                styles.providerCard,
                provider === providerOption.id && styles.selectedProviderCard,
              ]}
              onPress={() => setProvider(providerOption.id)}
            >
              <View
                style={[
                  styles.providerColor,
                  { backgroundColor: providerOption.color },
                ]}
              />
              <Text style={styles.providerName}>{providerOption.name}</Text>
              {provider === providerOption.id && (
                <Text style={styles.checkmark}>✓</Text>
              )}
            </TouchableOpacity>
          ))}

          <View style={styles.inputGroup}>
            <Text style={styles.inputLabel}>Phone Number</Text>
            <TextInput
              style={styles.textInput}
              value={phoneNumber}
              onChangeText={setPhoneNumber}
              placeholder="+223XXXXXXXX"
              keyboardType="phone-pad"
              maxLength={12}
            />
          </View>
        </View>
      )}

      <TouchableOpacity
        style={[
          styles.payButton,
          processing && styles.payButtonDisabled,
        ]}
        onPress={processPayment}
        disabled={processing}
      >
        {processing ? (
          <ActivityIndicator color="#ffffff" />
        ) : (
          <Text style={styles.payButtonText}>
            Pay {formatCurrency(amount)}
          </Text>
        )}
      </TouchableOpacity>
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f5f5f5',
  },
  header: {
    backgroundColor: '#ffffff',
    padding: 20,
    borderBottomWidth: 1,
    borderBottomColor: '#e0e0e0',
  },
  title: {
    fontSize: 24,
    fontWeight: 'bold',
    color: '#333',
    marginBottom: 20,
  },
  amountCard: {
    backgroundColor: '#f8f9fa',
    padding: 16,
    borderRadius: 8,
    alignItems: 'center',
  },
  amountLabel: {
    fontSize: 14,
    color: '#666',
    marginBottom: 4,
  },
  amountValue: {
    fontSize: 28,
    fontWeight: 'bold',
    color: '#2c5530',
    marginBottom: 4,
  },
  invoiceId: {
    fontSize: 12,
    color: '#888',
  },
  section: {
    backgroundColor: '#ffffff',
    marginTop: 10,
    padding: 20,
  },
  sectionTitle: {
    fontSize: 18,
    fontWeight: '600',
    color: '#333',
    marginBottom: 16,
  },
  methodCard: {
    flexDirection: 'row',
    alignItems: 'center',
    padding: 16,
    backgroundColor: '#f8f9fa',
    borderRadius: 8,
    marginBottom: 12,
    borderWidth: 2,
    borderColor: 'transparent',
  },
  selectedMethodCard: {
    borderColor: '#007bff',
    backgroundColor: '#e7f3ff',
  },
  methodIcon: {
    fontSize: 24,
    marginRight: 16,
  },
  methodName: {
    flex: 1,
    fontSize: 16,
    color: '#333',
  },
  checkmark: {
    fontSize: 18,
    color: '#007bff',
    fontWeight: 'bold',
  },
  providerCard: {
    flexDirection: 'row',
    alignItems: 'center',
    padding: 16,
    backgroundColor: '#f8f9fa',
    borderRadius: 8,
    marginBottom: 12,
    borderWidth: 2,
    borderColor: 'transparent',
  },
  selectedProviderCard: {
    borderColor: '#007bff',
    backgroundColor: '#e7f3ff',
  },
  providerColor: {
    width: 20,
    height: 20,
    borderRadius: 10,
    marginRight: 16,
  },
  providerName: {
    flex: 1,
    fontSize: 16,
    color: '#333',
  },
  inputGroup: {
    marginTop: 16,
  },
  inputLabel: {
    fontSize: 14,
    color: '#666',
    marginBottom: 8,
  },
  textInput: {
    backgroundColor: '#ffffff',
    borderWidth: 1,
    borderColor: '#ddd',
    borderRadius: 8,
    padding: 12,
    fontSize: 16,
  },
  payButton: {
    backgroundColor: '#007bff',
    margin: 20,
    padding: 16,
    borderRadius: 8,
    alignItems: 'center',
  },
  payButtonDisabled: {
    backgroundColor: '#ccc',
  },
  payButtonText: {
    color: '#ffffff',
    fontSize: 18,
    fontWeight: 'bold',
  },
});

export default PaymentScreen;
```

## Server-Side Integration Examples

### Node.js Express Webhook Handler

```javascript
// webhooks/payment-webhook.js
const express = require('express');
const crypto = require('crypto');
const { maagiAPI } = require('../services/maagi-api');

const router = express.Router();

// Webhook signature verification
const verifyWebhookSignature = (payload, signature, secret) => {
  const hmac = crypto.createHmac('sha256', secret);
  hmac.update(payload, 'utf8');
  const computed = hmac.digest('hex');
  
  return crypto.timingSafeEqual(
    Buffer.from(signature, 'hex'),
    Buffer.from(computed, 'hex')
  );
};

// Orange Money webhook handler
router.post('/webhook/orange-money', express.raw({ type: 'application/json' }), async (req, res) => {
  try {
    const signature = req.headers['x-webhook-signature'];
    const secret = process.env.ORANGE_MONEY_WEBHOOK_SECRET;
    
    if (!verifyWebhookSignature(req.body, signature, secret)) {
      return res.status(401).json({ error: 'Invalid signature' });
    }

    const webhookData = JSON.parse(req.body.toString());
    
    // Process the webhook
    await processOrangeMoneyWebhook(webhookData);
    
    res.status(200).json({ status: 'processed' });
  } catch (error) {
    console.error('Orange Money webhook error:', error);
    res.status(500).json({ error: 'Webhook processing failed' });
  }
});

async function processOrangeMoneyWebhook(data) {
  const { transaction_id, reference, status, amount } = data;
  
  // Update payment status in your local database
  await updatePaymentStatus(reference, status, {
    external_reference: transaction_id,
    amount: amount,
    provider_response: data,
  });
  
  // Send notification to user
  if (status === 'completed') {
    await sendPaymentConfirmation(reference);
  } else if (status === 'failed') {
    await sendPaymentFailureNotification(reference);
  }
}

module.exports = router;
```

### Python Django Integration

```python
# services/maagi_api.py
import requests
import json
from typing import Dict, List, Optional
from datetime import datetime
import os

class MaagiAPIClient:
    def __init__(self):
        self.base_url = os.environ.get('MAAGI_API_URL', 'http://localhost:8080')
        self.tenant_id = os.environ.get('MAAGI_TENANT_ID')
        self.user_id = os.environ.get('MAAGI_USER_ID')
        
        self.headers = {
            'Content-Type': 'application/json',
            'X-Tenant-ID': self.tenant_id,
            'X-User-ID': self.user_id,
        }
    
    def _request(self, method: str, endpoint: str, data: Optional[Dict] = None) -> Dict:
        url = f"{self.base_url}{endpoint}"
        
        try:
            response = requests.request(
                method=method,
                url=url,
                headers=self.headers,
                json=data,
                timeout=30
            )
            response.raise_for_status()
            return response.json()
        except requests.exceptions.RequestException as e:
            raise Exception(f"API request failed: {str(e)}")
    
    def create_invoice(self, invoice_data: Dict) -> Dict:
        return self._request('POST', '/api/v1/invoices', invoice_data)
    
    def get_invoices(self, params: Optional[Dict] = None) -> Dict:
        endpoint = '/api/v1/invoices'
        if params:
            query_string = '&'.join([f"{k}={v}" for k, v in params.items()])
            endpoint += f"?{query_string}"
        return self._request('GET', endpoint)
    
    def initiate_payment(self, payment_data: Dict) -> Dict:
        return self._request('POST', '/api/v1/payments', payment_data)
    
    def get_financial_summary(self, from_date: str, to_date: str) -> Dict:
        endpoint = f'/api/v1/reporting/financial-summary?from={from_date}&to={to_date}'
        return self._request('GET', endpoint)

# Django view example
from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.utils.decorators import method_decorator
from django.views import View
import json

@method_decorator(csrf_exempt, name='dispatch')
class InvoiceAPIView(View):
    def __init__(self):
        super().__init__()
        self.maagi_api = MaagiAPIClient()
    
    def post(self, request):
        try:
            data = json.loads(request.body)
            invoice = self.maagi_api.create_invoice(data)
            return JsonResponse(invoice)
        except Exception as e:
            return JsonResponse({'error': str(e)}, status=500)
    
    def get(self, request):
        try:
            params = dict(request.GET.items())
            invoices = self.maagi_api.get_invoices(params)
            return JsonResponse(invoices)
        except Exception as e:
            return JsonResponse({'error': str(e)}, status=500)
```

## Error Handling Best Practices

### TypeScript Error Handler

```typescript
// utils/error-handler.ts
interface APIError {
  code: string;
  message: string;
  details?: any;
  timestamp: string;
  request_id?: string;
}

export class MaagiAPIError extends Error {
  public code: string;
  public details?: any;
  public requestId?: string;

  constructor(error: APIError) {
    super(error.message);
    this.name = 'MaagiAPIError';
    this.code = error.code;
    this.details = error.details;
    this.requestId = error.request_id;
  }

  isValidationError(): boolean {
    return this.code === 'VALIDATION_ERROR';
  }

  isAuthenticationError(): boolean {
    return this.code === 'UNAUTHORIZED';
  }

  isPaymentError(): boolean {
    return ['INSUFFICIENT_FUNDS', 'PAYMENT_FAILED'].includes(this.code);
  }
}

export const handleAPIError = (error: any): MaagiAPIError => {
  if (error instanceof MaagiAPIError) {
    return error;
  }

  if (error.response?.data?.error) {
    return new MaagiAPIError(error.response.data.error);
  }

  return new MaagiAPIError({
    code: 'UNKNOWN_ERROR',
    message: error.message || 'An unexpected error occurred',
    timestamp: new Date().toISOString(),
  });
};

// Usage in React component
const handlePayment = async () => {
  try {
    const payment = await maagiAPI.initiatePayment(paymentData);
    setPaymentResult(payment);
  } catch (error) {
    const apiError = handleAPIError(error);
    
    if (apiError.isPaymentError()) {
      setErrorMessage('Payment failed. Please try again or use a different payment method.');
    } else if (apiError.isValidationError()) {
      setErrorMessage(`Invalid data: ${apiError.details?.field || 'Please check your input'}`);
    } else {
      setErrorMessage('An unexpected error occurred. Please try again later.');
    }
  }
};
```

## Testing Examples

### Jest Unit Tests

```typescript
// __tests__/api-client.test.ts
import { maagiAPI } from '../api/api-client';
import fetchMock from 'jest-fetch-mock';

fetchMock.enableMocks();

describe('MaagiFinancialAPI', () => {
  beforeEach(() => {
    fetchMock.resetMocks();
  });

  it('should create an invoice successfully', async () => {
    const mockInvoice = {
      id: '123',
      invoice_number: 'INV-2025-001',
      amount: { amount: 100000, currency: 'XOF' },
      status: 'draft',
    };

    fetchMock.mockResponseOnce(JSON.stringify(mockInvoice));

    const invoiceData = {
      invoice_number: 'INV-2025-001',
      client_id: 'client-123',
      amount: { amount: 100000, currency: 'XOF' },
      due_date: '2025-09-10T00:00:00Z',
      description: 'Test invoice',
      items: [],
    };

    const result = await maagiAPI.createInvoice(invoiceData);

    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/invoices',
      expect.objectContaining({
        method: 'POST',
        headers: expect.objectContaining({
          'Content-Type': 'application/json',
          'X-Tenant-ID': expect.any(String),
          'X-User-ID': expect.any(String),
        }),
        body: JSON.stringify(invoiceData),
      })
    );

    expect(result).toEqual(mockInvoice);
  });

  it('should handle API errors properly', async () => {
    fetchMock.mockResponseOnce(
      JSON.stringify({
        error: {
          code: 'VALIDATION_ERROR',
          message: 'Invalid amount',
          details: { field: 'amount' },
        },
      }),
      { status: 400 }
    );

    await expect(maagiAPI.createInvoice({} as any)).rejects.toThrow('Invalid amount');
  });
});
```

## Performance Optimization

### Caching Strategy

```typescript
// utils/cache.ts
interface CacheItem<T> {
  data: T;
  timestamp: number;
  ttl: number;
}

class APICache {
  private cache = new Map<string, CacheItem<any>>();

  set<T>(key: string, data: T, ttl: number = 5 * 60 * 1000): void {
    this.cache.set(key, {
      data,
      timestamp: Date.now(),
      ttl,
    });
  }

  get<T>(key: string): T | null {
    const item = this.cache.get(key);
    if (!item) return null;

    if (Date.now() - item.timestamp > item.ttl) {
      this.cache.delete(key);
      return null;
    }

    return item.data;
  }

  clear(): void {
    this.cache.clear();
  }
}

export const apiCache = new APICache();

// Usage in API client
export const getCachedInvoiceStats = async (from: string, to: string): Promise<InvoiceStats> => {
  const cacheKey = `invoice-stats-${from}-${to}`;
  const cached = apiCache.get<InvoiceStats>(cacheKey);
  
  if (cached) {
    return cached;
  }

  const stats = await maagiAPI.getInvoiceStats({ from, to });
  apiCache.set(cacheKey, stats, 2 * 60 * 1000); // Cache for 2 minutes
  return stats;
};
```

This comprehensive guide provides practical examples for integrating with the MAAGI Financial API across different platforms and use cases. Each example includes proper error handling, type safety, and performance considerations for production use.