<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind ERP" />

# GoWind ERP

**Out-of-the-box ERP for small business: procurement, inventory & finance as one document-driven flow — no implementation consultants, up and running in half a day**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![Flutter](https://img.shields.io/badge/Flutter-3.x-02569B?logo=flutter&logoColor=white)](https://flutter.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.9-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-erp?style=flat-square)](https://github.com/tx7do/go-wind-erp/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)
[![Codecov](https://codecov.io/gh/tx7do/go-wind-erp/graph/badge.svg)](https://codecov.io/gh/tx7do/go-wind-erp)

**English** | [中文](./README.zh-CN.md) | [日本語](./README.ja-JP.md)

[Product Intro](https://www.gowind.cloud/erp/intro.html) · [Live Demo](https://admin.erp.gowind.cloud/#/) · [Enterprise Edition](https://erp.gowind.cloud/) · [Editions](#editions)

</div>

---

Procurement, inventory, and finance — the core of a small business — run as one system: approved purchase orders automatically create payables, goods receipts write stock back, low stock triggers replenishment proposals, and AP aging is always one click away. Data is entered once and flows everywhere. No implementation consultants, no months-long rollout.

**GoWind ERP in three sentences:**

- **No implementation consultants** — Sign up and go: tenant, departments, roles, and admin are initialized automatically; permissions, approvals, internal messaging, and audit are all built in
- **Up and running in half a day** — Admin console plus mobile app out of the box; the core flow — procure → approve → receive → stock → pay — works from day one, with warehouse scanning on the floor and an executive dashboard for management
- **Core business data fully connected** — Documents drive documents: an approved PO auto-creates its payable, receipts write stock back, low stock drafts a replenishment PO; data is entered once and takes effect across the whole chain

Developers are well served too: API-first (RESTful / gRPC dual protocol with auto-generated OpenAPI docs), microservices, and native i18n — see the [Tech Stack](#tech-stack) below.

## Project Status

## Screenshots

| | |
|:---:|:---:|
| ![Purchase orders (approved)](docs/screenshots/purchase-orders.png) | ![Approval center](docs/screenshots/approval.png) |
| *Purchase orders (draft → submit → approve → receive → auto-complete)* | *Approval center (multi-level, self-approval blocked)* |
| ![AP aging report](docs/screenshots/aging.png) | ![Stock overview](docs/screenshots/dashboard.png) |
| *AP aging report* | *Stock overview dashboard* |


Both the common foundation capabilities of GoWind ERP — organization and permissions, authentication, audit, file storage, dictionaries, internal messaging, task scheduling, internationalization — and the three ERP business modules (Inventory/WMS, Procurement/SRM, Finance/AP) are implemented across the core backend service, the admin console, and the mobile app. The core business loops — PO approval through goods receipt into stock, payable-to-payment settlement, stock transfer and reversal, and low-stock auto-replenishment — are closed end to end, with regression tests covering the key consistency logic (receiving approval gate, single-transaction stock transfer, aging outstanding-balance reporting).

## Core Features

### Organization & Permissions

| Feature | Description |
|:---|:---|
| Multi-tenant Management | Tenant creation, enable/disable & data isolation; auto-init departments, roles & admin |
| User Management | Full lifecycle management, multi-role/dept/position binding |
| Role Management | Role & role group management with menu, API & data permissions |
| Permission Management | Permission groups, menu nodes & permission points, policy-engine-driven authorization, button-level control |
| Menu Management | Visual menu config with directory/page/button levels, dynamic rendering by permission |
| Department & Position Management | Multi-level department trees and position hierarchies with user binding |
| Authentication & Login Policy | JWT issuance & validation, login policy config, credential & token cache management |

### System & Operations

| Feature | Description |
|:---|:---|
| Audit Logs | Full-link audit of login, operation, API call, data access, permission change & policy evaluation — operator, IP, params & results |
| File Management | Unified upload/download to local or object storage, preview & grouping |
| Dictionary Management | Data dictionary categories & items with linked multilingual translation |
| Internal Messaging | Multi-level message categories, targeted delivery & read-status tracking, personal inbox |
| Task Scheduling | Cron job management, start/pause/execute, execution history & logs |
| Multi-language Management | Language management, unified translation for content, menus & UI text |

### ERP Business Modules

| Module | Description |
|:---|:---|
| Inventory / WMS | Warehouse & stock management (state machine), inbound/outbound movements (server-verified write-back), cross-warehouse transfer (single-transaction atomic), movement reversal (idempotent), low-stock auto-replenishment proposals (draft PO via the approval rail), executive dashboard aggregation & 30-day movement trend |
| Procurement / SRM | Supplier management, full PO lifecycle (draft → submit → approve → revise-and-resubmit → receive → auto-complete on full receipt / cancel), per-item goods receipt with approval gate & over-receipt guard |
| Finance / AP | Payables (auto-created on PO approval), payment requests (applied via the approval rail), partial-payment & settlement state machine, AP aging report |
| Approval Rail (cross-module) | Unified approval for POs / payments / replenishments; applicant & approver derived server-side, self-approval blocked; resolution notifies the applicant, with downstream notifications on replenishment-draft creation and PO auto-completion |
| Mobile business features | WMS scanning (in/out / transfer / reversal), approval center, executive dashboard |

## Editions

GoWind ERP follows an **Open Core** model. The **Open Source edition (MIT)** is built for small businesses with a complete procurement, inventory, AP, approval, and mobile loop — free for commercial use and **ready for self-service secondary development**. For mid-to-large enterprises needing broader workflows, deeper analytics, and guaranteed delivery, check out **GoWind ERP Enterprise (Commercial)**.

| Aspect | Open Source (Small Business) | Enterprise (Mid-to-Large) |
|:---|:---:|:---:|
| Target audience | Small businesses / teams / evaluation | Mid-to-large enterprises / complex ops |
| Procurement / Inventory / Finance AP / Approvals / Mobile | ✅ Complete core loop | ✅ |
| Multi-tenant / RBAC / Audit / i18n / Cron tasks | ✅ | ✅ |
| Full sales suite (opportunities, quotations, price lists, invoicing) | — | ✅ |
| Customer 360, credit control & advanced analytics | Basic credit limit | ✅ 360 overview, exposure alerts, margin & forecast |
| Batch master-data import & advanced tooling | — | ✅ |
| License | MIT (free commercial use) | Commercial (closed source) |
| Secondary dev / customization | ✅ Self-service secondary development | ✅ Official custom development |
| Support & delivery | Community support | Dedicated support, on-prem rollout & SLA |

> Learn more: [Product Intro](https://www.gowind.cloud/erp/intro.html) · [Live Demo](https://admin.erp.gowind.cloud/#/) · [Enterprise Site](https://erp.gowind.cloud/)

## Tech Stack

### Backend

| Layer | Technology | Description |
|:---|:---|:---|
| Language | [Go 1.25+](https://go.dev/) | High-performance compiled language |
| Framework | [go-kratos](https://go-kratos.dev/) | Microservice framework |
| DI | Hand-written assembly (`wiring.go`) | No DI framework; `make register` assists module registration |
| ORM | [Ent](https://entgo.io/) | Go entity framework |
| Database | [PostgreSQL](https://www.postgresql.org/) | Relational database |
| Cache | [Redis](https://redis.io/) | In-memory data store |
| Object Storage | [SeaweedFS](https://github.com/seaweedfs/seaweedfs) | S3-compatible object storage — the replacement after MinIO Community went unmaintained; the container service name stays minio |
| Service Registry | [Etcd](https://etcd.io/) | Service discovery & configuration |
| Tracing | [Jaeger](https://www.jaegertracing.io/) + [OpenTelemetry](https://opentelemetry.io/) | Distributed observability |
| API Definition | [Protobuf](https://protobuf.dev/) + [buf.build](https://buf.build/) | Contract-first API design |

### Admin Frontend

| Technology | Description |
|:---|:---|
| [Vue 3](https://vuejs.org/) | Progressive frontend framework |
| [TypeScript](https://www.typescriptlang.org/) | Type-safe development |
| [Ant Design Vue](https://antdv.com/) | Enterprise UI component library |
| [Vben Admin](https://doc.vben.pro/) | Admin management framework |

### Mobile Frontend

| Version | Tech Stack | Use Case |
|:---|:---|:---|
| Flutter | [Flutter](https://flutter.dev/) + [BLoC](https://bloclibrary.dev/) | Cross-platform native app |

## Project Structure

```
go-wind-erp/
├── backend/                        # Backend services
│   ├── api/                        # Protobuf API definitions & generated code
│   │   ├── protos/                 # .proto source files
│   │   └── gen/                    # Generated code (Go / Dart / OpenAPI)
│   ├── app/
│   │   ├── admin/service/          # Admin BFF (HTTP/gRPC)
│   │   ├── app/service/            # Mobile BFF (HTTP/gRPC)
│   │   └── core/service/           # Core service (business logic + data layer)
│   ├── pkg/                        # Shared packages (auth/crypto/eventbus/JWT/middleware/OSS...)
│   └── scripts/                    # Deploy scripts (Docker/env setup)
├── frontend/
│   ├── admin/                      # Admin frontend (Vue3 + Ant Design Vue + Vben Admin)
│   └── app/
│       └── flutter_app/            # Mobile app (Flutter cross-platform native)
└── LICENSE
```

## Quick Start

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- Node.js 18+ & pnpm
- Flutter SDK
- buf (Protobuf toolchain)

### 1. Start Dependencies

```bash
cd backend

# Windows
.\scripts\docker\libs_only.ps1

# Linux / macOS
./scripts/docker/libs_only.sh
```

### 2. Start Backend

```bash
# Recommended: use gow CLI
gow run admin
gow run app
```

### 3. Start Frontend

```bash
# Admin panel
cd frontend/admin
pnpm install
pnpm dev

# Mobile app (Flutter)
cd frontend/app/flutter_app
flutter pub get
flutter run
```

### Common Commands

```bash
cd backend

# Generate Protobuf API code
make api

# Generate OpenAPI docs
make openapi

# Generate all code (ent + api + openapi)
make gen

# Build all services
make build

# Run tests
make test
```

> For more development workflows, see [Backend Docs](./backend/README.md) and [Scripts Guide](./backend/scripts/WORKFLOWS_AND_BEST_PRACTICES.md).

## Contact

- WeChat: `yang_lin_bo` (Note: `go-wind-erp`)

## Contributing

We welcome all forms of contribution, including but not limited to:

- Submit [Issues](../../issues) to report bugs or suggest features
- Submit [Pull Requests](../../pulls) to fix issues or add features
- Improve documentation and translations
- Share your experience

## License

This project is licensed under the [MIT License](./LICENSE).

## Acknowledgements

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

Thanks to [JetBrains](https://jb.gg/OpenSource) for providing free GoLand & WebStorm open source licenses.
