package model

// GuiaStatus represents the execution state of a tax slip.
type GuiaStatus string

const (
	StatusPending GuiaStatus = "pending"
	StatusRunning GuiaStatus = "running"
	StatusSuccess GuiaStatus = "success"
	StatusError   GuiaStatus = "error"
)

// Supported tax slip types.
const (
	TipoICMS  = "ICMS"
	TipoDIFAL = "DIFAL"
	TipoST    = "ST"
	TipoICAN  = "ICAN"
	TipoICAU  = "ICAU"
	TipoFOT   = "FOT"
)

// AllTipos lists every recognized tax slip type in display order.
var AllTipos = []string{TipoICMS, TipoDIFAL, TipoST, TipoICAN, TipoICAU, TipoFOT}

// Loja represents a store branch (filial).
type Loja struct {
	ID              int64  `json:"id"`
	Filial          string `json:"filial"`
	UF              string `json:"uf"`
	CNPJ            string `json:"cnpj"`
	IE              string `json:"ie"`
	MunicipioCodigo string `json:"municipioCodigo"`
	ExtraJSON       string `json:"extraJson"`
	Active          bool   `json:"active"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

// LojaInput holds validated user input for creating or updating a branch.
type LojaInput struct {
	ID              int64  `json:"id"`
	Filial          string `json:"filial"`
	UF              string `json:"uf"`
	CNPJ            string `json:"cnpj"`
	IE              string `json:"ie"`
	MunicipioCodigo string `json:"municipioCodigo"`
	ExtraJSON       string `json:"extraJson"`
	Active          bool   `json:"active"`
}

// PortalConfig stores state portal URLs and optional JSON configuration per UF and tax type.
type PortalConfig struct {
	ID         int64  `json:"id"`
	UF         string `json:"uf"`
	TipoGuia   string `json:"tipoGuia"`
	URL        string `json:"url"`
	ConfigJSON string `json:"configJson"`
	Active     bool   `json:"active"`
	UpdatedAt  string `json:"updatedAt"`
}

// PortalConfigInput holds user input for creating or updating a portal configuration.
type PortalConfigInput struct {
	ID         int64  `json:"id"`
	UF         string `json:"uf"`
	TipoGuia   string `json:"tipoGuia"`
	URL        string `json:"url"`
	ConfigJSON string `json:"configJson"`
	Active     bool   `json:"active"`
}

// Guia represents a tax slip joined with its branch metadata.
type Guia struct {
	ID            int64      `json:"id"`
	LojaID        int64      `json:"lojaId"`
	Filial        string     `json:"filial"`
	UF            string     `json:"uf"`
	CNPJ          string     `json:"cnpj"`
	IE            string     `json:"ie"`
	Periodo       string     `json:"periodo"`       // YYYY-MM
	Vencimento    string     `json:"vencimento"`    // YYYY-MM-DD
	Tipo          string     `json:"tipo"`          // ICMS, DIFAL, ST, ...
	ValorCentavos int64      `json:"valorCentavos"` // integer cents
	FCPCentavos   int64      `json:"fcpCentavos"`   // integer cents
	Notas         []string   `json:"notas"`
	Fretes        []string   `json:"fretes"`
	Status        GuiaStatus `json:"status"`
	PDFPath       string     `json:"pdfPath"`
	LastError     string     `json:"lastError"`
	GeneratedAt   string     `json:"generatedAt"`
	CreatedAt     string     `json:"createdAt"`
	UpdatedAt     string     `json:"updatedAt"`
}

// GuiaInput holds form input for creating or updating a Guia.
type GuiaInput struct {
	ID         int64    `json:"id"`
	LojaID     int64    `json:"lojaId"`
	Periodo    string   `json:"periodo"`    // accepts YYYY-MM or MM/YYYY
	Vencimento string   `json:"vencimento"` // accepts YYYY-MM-DD or DD/MM/YYYY
	Tipo       string   `json:"tipo"`
	Valor      string   `json:"valor"` // accepts BRL (1.234,56) or US (1234.56)
	FCP        string   `json:"fcp"`
	Notas      []string `json:"notas"`
	Fretes     []string `json:"fretes"`
}

// GuiaFilter filters listed guias in SQL.
type GuiaFilter struct {
	Search  string `json:"search"`
	UF      string `json:"uf"`
	Periodo string `json:"periodo"`
	Tipo    string `json:"tipo"`
	Status  string `json:"status"`
}

// GenerationLog records a single generation attempt for auditability.
type GenerationLog struct {
	ID           int64  `json:"id"`
	GuiaID       int64  `json:"guiaId"`
	Filial       string `json:"filial"`
	UF           string `json:"uf"`
	Tipo         string `json:"tipo"`
	Periodo      string `json:"periodo"`
	StartedAt    string `json:"startedAt"`
	FinishedAt   string `json:"finishedAt"`
	DurationMS   int64  `json:"durationMs"`
	Status       string `json:"status"` // success | error | cancelled
	PDFPath      string `json:"pdfPath"`
	ErrorMessage string `json:"errorMessage"`
}

// LogFilter filters execution logs.
type LogFilter struct {
	Search string `json:"search"`
	Status string `json:"status"`
	GuiaID int64  `json:"guiaId"`
	Limit  int    `json:"limit"`
}

// AppSettings contains user-configurable paths and browser automation options.
type AppSettings struct {
	OutputDirTemplate  string `json:"outputDirTemplate"`
	OutputFileTemplate string `json:"outputFileTemplate"`
	BrowserHeadless    bool   `json:"browserHeadless"`
	BrowserPath        string `json:"browserPath"`
	MaxConcurrency     int    `json:"maxConcurrency"`
	JobTimeoutSeconds  int    `json:"jobTimeoutSeconds"`
	PaymentCutoffHour  int    `json:"paymentCutoffHour"`
}

// DefaultSettings returns safe initial defaults for a fresh installation.
func DefaultSettings() AppSettings {
	return AppSettings{
		OutputDirTemplate:  `C:\Guias\Loja {{filial}}\{{ano}}\{{tipo_destino}}\{{mes}}-{{ano}}`,
		OutputFileTemplate: `Lj{{filial}}_{{tipo_arquivo}}_{{mes}}{{ano}}.pdf`,
		BrowserHeadless:    true,
		BrowserPath:        "",
		MaxConcurrency:     2,
		JobTimeoutSeconds:  120,
		PaymentCutoffHour:  9,
	}
}

// Import row statuses.
const (
	ImportValid     = "valid"
	ImportDuplicate = "duplicate"
	ImportError     = "error"
)

// ImportPreviewRow describes a parsed Excel row before committing to SQLite.
type ImportPreviewRow struct {
	RowNumber     int      `json:"rowNumber"`
	Status        string   `json:"status"` // valid | duplicate | error
	Error         string   `json:"error"`
	LojaID        int64    `json:"lojaId"`
	Filial        string   `json:"filial"`
	UF            string   `json:"uf"`
	Periodo       string   `json:"periodo"`       // YYYY-MM
	Vencimento    string   `json:"vencimento"`    // YYYY-MM-DD
	Tipo          string   `json:"tipo"`
	ValorCentavos int64    `json:"valorCentavos"`
	FCPCentavos   int64    `json:"fcpCentavos"`
	Notas         []string `json:"notas"`
	Fretes        []string `json:"fretes"`
}

// ImportPreview summarizes an Excel file validation pass.
type ImportPreview struct {
	FilePath       string             `json:"filePath"`
	TotalRows      int                `json:"totalRows"`
	ValidCount     int                `json:"validCount"`
	DuplicateCount int                `json:"duplicateCount"`
	ErrorCount     int                `json:"errorCount"`
	Rows           []ImportPreviewRow `json:"rows"`
}

// ImportCommitResult summarizes the committed import operation.
type ImportCommitResult struct {
	Inserted int `json:"inserted"`
	Skipped  int `json:"skipped"`
}

// GenerationEvent is pushed over Wails runtime events as each job progresses.
type GenerationEvent struct {
	GuiaID    int64      `json:"guiaId"`
	Status    GuiaStatus `json:"status"`
	Step      string     `json:"step"`
	PDFPath   string     `json:"pdfPath"`
	Error     string     `json:"error"`
	UpdatedAt string     `json:"updatedAt"`
}

// BatchProgress reports aggregate progress for the active generation batch.
type BatchProgress struct {
	Total     int   `json:"total"`
	Completed int   `json:"completed"`
	Succeeded int   `json:"succeeded"`
	Failed    int   `json:"failed"`
	Cancelled bool  `json:"cancelled"`
	ElapsedMS int64 `json:"elapsedMs"`
	Active    bool  `json:"active"`
}

// PathPreview shows the resolved output path and observation text for a sample or real guia.
type PathPreview struct {
	Dir         string `json:"dir"`
	FileName    string `json:"fileName"`
	FullPath    string `json:"fullPath"`
	Observation string `json:"observation"`
	Error       string `json:"error"`
}

// AppInfo exposes basic metadata about the desktop application.
type AppInfo struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	OS              string `json:"os"`
	DataDir         string `json:"dataDir"`
	SupportedStates []string `json:"supportedStates"`
}
