# GuiaManager

Aplicativo desktop em **Go + Wails v2 + Angular 22 (SCSS)** para automação e gerenciamento de **guias fiscais estaduais**, com banco **SQLite** local, importação de planilhas Excel com pré-visualização e automação via **go-rod** (CDP).

> **Escopo atual (v0.1):** Emissão implementada para **MG** (`ICMS`, `DIFAL`, `ST`). Os demais estados (`BA`, `ES`, `MA`, `MT`, `PA`, `RJ`, `SP`, `TO`) e o gerenciamento de **Certificados digitais (A1)** serão adicionados nas próximas etapas.  
> O histórico da versão anterior em Python/Tkinter permanece preservado na branch `python-version`.

---

## Estrutura do Projeto

```text
guiamanager/
├── main.go                          # Bootstrap Wails v2 + embed de frontend/dist
├── app.go                           # API exposta ao frontend (gera bindings TS)
├── cmd/import-legacy/               # CLI único para importar Lojas/Sites do banco Python antigo
├── internal/
│   ├── model/                       # Structs puras (sem I/O)
│   ├── store/                       # SQLite (modernc.org/sqlite) + migrations embarcadas
│   ├── rules/                       # Regras puras: observação, data de pagamento, moeda, templates
│   ├── excel/                       # Leitura/validação .xlsx via excelize/v2
│   └── generator/
│       ├── browser/                 # Gerenciador go-rod com pasta temp isolada e timeout
│       └── mg/                      # Fluxo parametrizado SEFAZ-MG (ICMS, DIFAL, ST)
└── frontend/                        # Angular 22 (standalone + Signals + Signal Forms + SCSS)
```

---

## Desenvolvimento e Build

### Pré-requisitos
- Go `1.27+`
- Wails CLI `v2`
- Node.js + Angular CLI
- Google Chrome ou Microsoft Edge instalado (ou caminho configurado em **Configurações → Caminhos & Automação**)

### Rodar em desenvolvimento
```bash
wails dev
```

### Build de produção (Windows)
```bash
wails build
```
O executável será gerado em `build/bin/guiamanager.exe`.

### Testes
```bash
go test ./...
go vet ./...
```

---

## Dados Locais e Importação Legada

Por padrão, o banco SQLite e eventuais screenshots de depuração ficam em:
```text
%APPDATA%\GuiaManager\guiamanager.db
```
Defina `GUIAMANAGER_DATA_DIR` caso queira apontar para outra pasta em desenvolvimento/testes.

Para migrar `Sites` e `Lojas` de um banco Python antigo (`app_database.db`):
```bash
# Validar sem alterar o banco destino
go run ./cmd/import-legacy --from caminho/para/app_database.db --dry-run

# Importar para o banco padrão
go run ./cmd/import-legacy --from caminho/para/app_database.db
```

---

## Próximos Passos / Roadmap

1. Validar ao vivo no portal SEFAZ-MG o rótulo exato da receita `ICMS` (`receitaLabel` em **Configurações → Portais**) com `headless` desativado.
2. Portar os demais estados em pacotes sob `internal/generator/<uf>/`:
   - `ba`, `ma`, `pa`, `rj`, `sp`, `to` (via `go-rod`)
   - `mt` (`net/http` + API BCB SELIC)
   - `es` (`net/http` SOAP + mTLS) + migration `002_certificados.sql`

## Licença

MIT — consulte [LICENSE](LICENSE).
