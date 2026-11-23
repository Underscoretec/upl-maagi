# MAAGI Rental Module Integration Architecture

## System Architecture Overview

```mermaid
graph TB
    subgraph "Client Layer"
        WEB[Web Application]
        MOB[Mobile App]
        API_CLIENT[API Clients]
    end

    subgraph "API Gateway"
        GATEWAY[API Gateway]
        AUTH[Authentication]
        RATE_LIMIT[Rate Limiting]
    end

    subgraph "Rental Module"
        subgraph "Presentation Layer"
            LEASE_API[Lease API]
            PAYMENT_API[Payment API]
            TENANT_API[Tenant API]
        end
        
        subgraph "Application Layer"
            LEASE_SVC[Lease Service]
            PAYMENT_SVC[Payment Service]
            TENANT_SVC[Tenant Service]
            INTEGRATION_SVC[Integration Service]
        end
        
        subgraph "Infrastructure Layer"
            PROP_ADAPTER[Property Adapter]
            FIN_ADAPTER[Financial Adapter]
            EVENT_HANDLER[Event Handlers]
            RENTAL_REPO[Rental Repositories]
        end
    end

    subgraph "Property Module"
        PROP_API[Property API]
        PROP_SVC[Property Service]
        PROP_REPO[Property Repository]
    end

    subgraph "Financial Module"
        FIN_API[Financial API]
        PAY_SVC[Payment Service]
        INV_SVC[Invoice Service]
        FIN_REPO[Financial Repository]
    end

    subgraph "Shared Infrastructure"
        EVENT_BUS[Event Bus]
        DATABASE[(Database)]
        CACHE[(Redis Cache)]
        LOGGER[Logging Service]
    end

    subgraph "External Services"
        PAYMENT_GATEWAY[Payment Gateways]
        NOTIFICATION_SVC[Notification Service]
        FILE_STORAGE[File Storage]
    end

    %% Client connections
    WEB --> GATEWAY
    MOB --> GATEWAY
    API_CLIENT --> GATEWAY

    %% Gateway to APIs
    GATEWAY --> LEASE_API
    GATEWAY --> PAYMENT_API
    GATEWAY --> TENANT_API
    GATEWAY --> PROP_API
    GATEWAY --> FIN_API

    %% Rental Module internal connections
    LEASE_API --> LEASE_SVC
    PAYMENT_API --> PAYMENT_SVC
    TENANT_API --> TENANT_SVC

    LEASE_SVC --> INTEGRATION_SVC
    PAYMENT_SVC --> INTEGRATION_SVC
    TENANT_SVC --> INTEGRATION_SVC

    INTEGRATION_SVC --> PROP_ADAPTER
    INTEGRATION_SVC --> FIN_ADAPTER
    INTEGRATION_SVC --> EVENT_HANDLER

    PROP_ADAPTER --> PROP_SVC
    FIN_ADAPTER --> PAY_SVC
    FIN_ADAPTER --> INV_SVC

    LEASE_SVC --> RENTAL_REPO
    PAYMENT_SVC --> RENTAL_REPO
    TENANT_SVC --> RENTAL_REPO

    %% Cross-module connections
    PROP_SVC --> PROP_REPO
    PAY_SVC --> FIN_REPO
    INV_SVC --> FIN_REPO

    %% Event-driven communication
    INTEGRATION_SVC --> EVENT_BUS
    PROP_SVC --> EVENT_BUS
    PAY_SVC --> EVENT_BUS
    EVENT_BUS --> EVENT_HANDLER

    %% Database connections
    RENTAL_REPO --> DATABASE
    PROP_REPO --> DATABASE
    FIN_REPO --> DATABASE

    %% External service connections
    PAY_SVC --> PAYMENT_GATEWAY
    INTEGRATION_SVC --> NOTIFICATION_SVC
    PROP_SVC --> FILE_STORAGE

    %% Shared services
    INTEGRATION_SVC --> CACHE
    INTEGRATION_SVC --> LOGGER
```

## Data Flow Diagrams

### 1. Lease Creation Flow

```mermaid
sequenceDiagram
    participant Client
    participant API as Rental API
    participant LS as Lease Service
    participant IS as Integration Service
    participant PA as Property Adapter
    participant PS as Property Service
    participant FA as Financial Adapter
    participant FS as Financial Service
    participant EB as Event Bus
    participant DB as Database

    Client->>API: POST /leases
    API->>LS: CreateLease(request)
    LS->>IS: ValidatePropertyAvailability
    IS->>PA: ValidatePropertyAvailability
    PA->>PS: GetProperty + CheckAvailability
    PS->>DB: Query property
    DB-->>PS: Property data
    PS-->>PA: Property info
    PA-->>IS: Availability status
    IS-->>LS: Validation result

    alt Property Available
        LS->>DB: Create lease record
        LS->>IS: SetupLeaseIntegrations
        IS->>PA: ChangePropertyStatus("rented")
        PA->>PS: UpdatePropertyStatus
        PS->>DB: Update property
        IS->>FA: ProcessSecurityDeposit
        FA->>FS: InitiatePayment
        FS->>DB: Create payment record
        IS->>EB: Publish LeaseCreatedEvent
        LS-->>API: Lease created
        API-->>Client: 201 Created
    else Property Unavailable
        IS-->>LS: Property not available
        LS-->>API: Error response
        API-->>Client: 409 Conflict
    end
```

### 2. Payment Processing Flow

```mermaid
sequenceDiagram
    participant Tenant
    participant API as Payment API
    participant PS as Payment Service
    participant IS as Integration Service
    participant FA as Financial Adapter
    participant FS as Financial Service
    participant PG as Payment Gateway
    participant EB as Event Bus
    participant DB as Database

    Tenant->>API: POST /payments/initiate
    API->>PS: InitiateRentPayment
    PS->>DB: Create RentPayment record
    PS->>IS: ProcessFinancialPayment
    IS->>FA: InitiateRentPayment
    FA->>FS: InitiatePayment
    FS->>PG: ProcessPayment
    PG-->>FS: Payment initiated
    FS->>DB: Store payment details
    FS-->>FA: Payment response
    FA-->>IS: Payment info
    IS-->>PS: Integration response
    PS-->>API: Payment details
    API-->>Tenant: Payment instructions + redirect

    Note over Tenant,PG: Tenant completes payment externally

    PG->>FS: Webhook: Payment completed
    FS->>DB: Update payment status
    FS->>EB: Publish PaymentCompletedEvent
    EB->>IS: Handle payment event
    IS->>PS: UpdateRentPaymentStatus
    PS->>DB: Mark payment as paid
    IS->>FA: MarkInvoiceAsPaid
    FA->>FS: Update invoice
```

### 3. Property Status Change Flow

```mermaid
sequenceDiagram
    participant Admin
    participant PropAPI as Property API
    participant PropSvc as Property Service
    participant EB as Event Bus
    participant RentalHandler as Rental Event Handler
    participant IS as Integration Service
    participant LS as Lease Service
    participant DB as Database

    Admin->>PropAPI: PUT /properties/{id}/status
    PropAPI->>PropSvc: ChangePropertyStatus
    PropSvc->>DB: Update property status
    PropSvc->>EB: Publish PropertyStatusChangedEvent
    EB->>RentalHandler: Handle property event
    RentalHandler->>IS: HandlePropertyStatusChange
    
    alt Property Sold
        IS->>LS: FindActiveLeases
        LS->>DB: Query leases
        loop For each active lease
            IS->>LS: TerminateLease(reason: "Property sold")
            LS->>DB: Update lease status
            IS->>EB: Publish LeaseTerminatedEvent
        end
    else Property Under Repair
        IS->>LS: FindActiveLeases
        LS->>DB: Query leases
        loop For each active lease
            IS->>IS: NotifyTenantOfMaintenance
        end
    end
```

## Component Interaction Matrix

```mermaid
graph LR
    subgraph "Rental Module Components"
        R1[Lease Service]
        R2[Payment Service]
        R3[Tenant Service]
        R4[Integration Service]
    end
    
    subgraph "Property Module"
        P1[Property Service]
        P2[Listing Service]
        P3[Maintenance Service]
    end
    
    subgraph "Financial Module"
        F1[Payment Service]
        F2[Invoice Service]
        F3[Transaction Service]
    end
    
    subgraph "Communication Patterns"
        E1[Direct API Calls]
        E2[Event Publishing]
        E3[Event Consumption]
    end

    %% Rental to Property interactions
    R1 -.->|Property Validation| P1
    R4 -.->|Status Updates| P1
    P1 -.->|Status Changes| R4
    P3 -.->|Maintenance Events| R4

    %% Rental to Financial interactions
    R2 -.->|Payment Processing| F1
    R4 -.->|Invoice Generation| F2
    F1 -.->|Payment Events| R4
    F2 -.->|Invoice Events| R4

    %% Internal Rental interactions
    R1 --> R4
    R2 --> R4
    R3 --> R4
```

## Event Flow Architecture

```mermaid
graph TB
    subgraph "Event Sources"
        ES1[Lease Lifecycle]
        ES2[Payment Events]
        ES3[Property Changes]
        ES4[Maintenance Events]
    end

    subgraph "Event Bus"
        EB[Message Broker]
        ET1[Event Topics]
        EQ[Event Queues]
        EF[Event Filters]
    end

    subgraph "Event Consumers"
        EC1[Rental Event Handler]
        EC2[Property Event Handler]
        EC3[Financial Event Handler]
        EC4[Notification Handler]
    end

    subgraph "Event Actions"
        EA1[Update Property Status]
        EA2[Generate Invoices]
        EA3[Send Notifications]
        EA4[Trigger Workflows]
    end

    ES1 --> EB
    ES2 --> EB
    ES3 --> EB
    ES4 --> EB

    EB --> EC1
    EB --> EC2
    EB --> EC3
    EB --> EC4

    EC1 --> EA1
    EC1 --> EA2
    EC2 --> EA3
    EC3 --> EA4
```

## Security Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        CL1[Web Client]
        CL2[Mobile Client]
        CL3[API Client]
    end

    subgraph "Security Layer"
        SL1[API Gateway]
        SL2[Authentication Service]
        SL3[Authorization Service]
        SL4[Rate Limiting]
        SL5[Request Validation]
    end

    subgraph "Application Layer"
        AL1[Rental Services]
        AL2[Property Services]
        AL3[Financial Services]
    end

    subgraph "Data Layer"
        DL1[Tenant Isolation]
        DL2[Row Level Security]
        DL3[Encryption at Rest]
        DL4[Audit Logging]
    end

    CL1 --> SL1
    CL2 --> SL1
    CL3 --> SL1

    SL1 --> SL2
    SL1 --> SL3
    SL1 --> SL4
    SL1 --> SL5

    SL2 --> AL1
    SL3 --> AL2
    SL5 --> AL3

    AL1 --> DL1
    AL2 --> DL2
    AL3 --> DL3

    DL1 --> DL4
    DL2 --> DL4
    DL3 --> DL4
```

## Deployment Architecture

```mermaid
graph TB
    subgraph "Load Balancer"
        LB[Application Load Balancer]
    end

    subgraph "API Gateway Cluster"
        AG1[API Gateway 1]
        AG2[API Gateway 2]
        AG3[API Gateway 3]
    end

    subgraph "Rental Service Cluster"
        RS1[Rental Service 1]
        RS2[Rental Service 2]
        RS3[Rental Service 3]
    end

    subgraph "Property Service Cluster"
        PS1[Property Service 1]
        PS2[Property Service 2]
    end

    subgraph "Financial Service Cluster"
        FS1[Financial Service 1]
        FS2[Financial Service 2]
    end

    subgraph "Data Layer"
        DB1[(Primary Database)]
        DB2[(Read Replica 1)]
        DB3[(Read Replica 2)]
        CACHE[(Redis Cluster)]
    end

    subgraph "Message Infrastructure"
        MQ1[Message Queue 1]
        MQ2[Message Queue 2]
        MQ3[Message Queue 3]
    end

    subgraph "External Services"
        EXT1[Payment Gateways]
        EXT2[Notification Service]
        EXT3[File Storage]
        EXT4[Monitoring & Logging]
    end

    LB --> AG1
    LB --> AG2
    LB --> AG3

    AG1 --> RS1
    AG1 --> PS1
    AG1 --> FS1

    AG2 --> RS2
    AG2 --> PS2
    AG2 --> FS2

    AG3 --> RS3

    RS1 --> DB1
    RS2 --> DB2
    RS3 --> DB3

    PS1 --> DB1
    PS2 --> DB2

    FS1 --> DB1
    FS2 --> DB2

    RS1 --> CACHE
    RS2 --> CACHE
    RS3 --> CACHE

    RS1 --> MQ1
    RS2 --> MQ2
    RS3 --> MQ3

    FS1 --> EXT1
    FS2 --> EXT1

    RS1 --> EXT2
    PS1 --> EXT3
    
    RS1 --> EXT4
    PS1 --> EXT4
    FS1 --> EXT4
```

## Performance Considerations

### Caching Strategy

```mermaid
graph LR
    subgraph "Cache Layers"
        L1[L1: Application Cache]
        L2[L2: Redis Cache]
        L3[L3: Database Cache]
    end

    subgraph "Cache Patterns"
        CP1[Cache-Aside]
        CP2[Write-Through]
        CP3[Write-Behind]
        CP4[Refresh-Ahead]
    end

    subgraph "Cached Data"
        CD1[Property Details]
        CD2[Lease Information]
        CD3[Payment Status]
        CD4[User Sessions]
    end

    L1 --> CP1
    L2 --> CP2
    L3 --> CP3

    CP1 --> CD1
    CP2 --> CD2
    CP3 --> CD3
    CP4 --> CD4
```

### Monitoring & Observability

```mermaid
graph TB
    subgraph "Application Metrics"
        AM1[Response Times]
        AM2[Error Rates]
        AM3[Throughput]
        AM4[Resource Usage]
    end

    subgraph "Business Metrics"
        BM1[Lease Creation Rate]
        BM2[Payment Success Rate]
        BM3[Integration Failures]
        BM4[Property Utilization]
    end

    subgraph "Infrastructure Metrics"
        IM1[CPU Usage]
        IM2[Memory Usage]
        IM3[Disk I/O]
        IM4[Network Traffic]
    end

    subgraph "Monitoring Tools"
        MT1[Prometheus]
        MT2[Grafana]
        MT3[ELK Stack]
        MT4[APM Tools]
    end

    AM1 --> MT1
    AM2 --> MT2
    BM1 --> MT3
    IM1 --> MT4
```

This architecture provides a comprehensive view of how the rental module integrates with property and financial modules while maintaining scalability, security, and observability.