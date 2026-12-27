package mg

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"

	"github.com/LuizFTS/guiamanager/internal/generator"
	"github.com/LuizFTS/guiamanager/internal/generator/browser"
	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/rules"
)

const stepTimeout = 25 * time.Second

// Config stores customizable SEFAZ-MG dropdown labels loaded from portal_configs.config_json.
type Config struct {
	TipoTributo       string `json:"tipoTributo"`
	TipoIdentificacao string `json:"tipoIdentificacao"`
	ReceitaLabel      string `json:"receitaLabel"`
	ReceitaIndex      int    `json:"receitaIndex"` // 1-based fallback index (legacy ICMS used span[10])
}

var defaultConfigs = map[string]Config{
	model.TipoICMS: {
		TipoTributo:  "ICMS APURADO NO PERIODO",
		ReceitaIndex: 10,
	},
	model.TipoDIFAL: {
		TipoTributo:       "ICMS OUTROS",
		TipoIdentificacao: "Inscrição Estadual",
		ReceitaLabel:      "0317-8 - ICMS DIFERENCA DE ALIQUOTA",
	},
	model.TipoST: {
		TipoTributo:       "ICMS SUBSTITUICAO TRIBUTARIA",
		TipoIdentificacao: "Inscrição Estadual",
		ReceitaLabel:      "0313-7 - ICMS ST RECOLHIMENTO ANTECIPADO",
	},
}

// Generator emits SEFAZ-MG tax slips (ICMS, DIFAL, ST) using a single parameterized flow.
type Generator struct{}

// New creates a new MG generator.
func New() *Generator {
	return &Generator{}
}

// Generate automates the SEFAZ-MG DAE portal and saves the resulting PDF.
func (g *Generator) Generate(ctx context.Context, req generator.Request, onStep func(string)) (string, error) {
	if onStep == nil {
		onStep = func(string) {}
	}

	tipo := strings.ToUpper(strings.TrimSpace(req.Guia.Tipo))
	cfg, err := resolveConfig(tipo, req.Portal.ConfigJSON)
	if err != nil {
		return "", err
	}
	portalURL := strings.TrimSpace(req.Portal.URL)
	if portalURL == "" {
		return "", fmt.Errorf("URL do portal MG/%s não configurada em Configurações > Portais", tipo)
	}

	monthName, err := rules.PeriodoMonthNamePT(req.Guia.Periodo)
	if err != nil {
		return "", err
	}
	year, _, err := rules.PeriodoParts(req.Guia.Periodo)
	if err != nil {
		return "", err
	}
	dueDateBR := rules.FormatDateBR(req.Guia.Vencimento)
	valorPlain := rules.FormatMoneyPlain(req.Guia.ValorCentavos)

	onStep("Abrindo navegador")
	sess, err := browser.Open(ctx, req.Settings.BrowserHeadless, req.Settings.BrowserPath)
	if err != nil {
		return "", err
	}
	defer sess.Close()

	beforeFiles, err := browser.SnapshotDir(sess.DownloadDir)
	if err != nil {
		return "", fmt.Errorf("snapshot da pasta de download: %w", err)
	}

	// Accept JS alerts raised by the portal (e.g. after calculating interest/fine).
	pageCtx := sess.Page.Context(ctx)
	go pageCtx.EachEvent(func(_ *proto.PageJavascriptDialogOpening) {
		_ = proto.PageHandleJavaScriptDialog{Accept: true}.Call(pageCtx)
	})()

	fail := func(step string, err error) (string, error) {
		shot := browser.SaveDebugScreenshot(sess.Page, req.DebugDir, fmt.Sprintf("mg_%s_%s", req.Guia.Filial, tipo))
		if shot != "" {
			return "", fmt.Errorf("MG (%s) falhou em %q: %w (screenshot: %s)", tipo, step, err, shot)
		}
		return "", fmt.Errorf("MG (%s) falhou em %q: %w", tipo, step, err)
	}

	onStep("Abrindo portal SEFAZ-MG")
	if err := sess.Page.Context(ctx).Navigate(portalURL); err != nil {
		return fail("abrir portal", err)
	}

	// Step 1: Select tax category (tipoTributo) and advance.
	onStep("Selecionando tipo de receita")
	if err := sess.TypeXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[2]/tbody/tr[2]/td[2]/div/input`, cfg.TipoTributo, stepTimeout); err != nil {
		return fail("digitar tipo de tributo", err)
	}
	optionXPath := fmt.Sprintf(`//*[@id="containerConteudoPrincipal"]/div/form/table[2]/tbody/tr[2]/td[2]/div/div[2]/span[text()=%q]`, cfg.TipoTributo)
	if err := sess.ClickXPath(ctx, optionXPath, stepTimeout); err != nil {
		return fail("selecionar tipo de tributo", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[3]/tbody/tr/td/a`, stepTimeout); err != nil {
		return fail("avançar etapa inicial", err)
	}

	// Step 2: Identification type (DIFAL/ST) and IE lookup.
	onStep("Consultando inscrição estadual")
	if cfg.TipoIdentificacao != "" {
		if err := sess.ClickXPath(ctx, `//*[@id="divTipoIdentificacao"]/div/input`, stepTimeout); err != nil {
			return fail("abrir tipo de identificação", err)
		}
		idOpt := fmt.Sprintf(`//*[@id="divTipoIdentificacao"]/div/div[2]/span[text()=%q]`, cfg.TipoIdentificacao)
		if err := sess.ClickXPath(ctx, idOpt, stepTimeout); err != nil {
			return fail("selecionar tipo de identificação", err)
		}
	}
	if err := sess.TypeXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[2]/tbody/tr[3]/td[2]/input`, req.Guia.IE, stepTimeout); err != nil {
		return fail("informar IE", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[2]/tbody/tr[3]/td[3]/a`, stepTimeout); err != nil {
		return fail("pesquisar IE", err)
	}

	// Step 3: Specific receita code/label.
	onStep("Selecionando código de receita")
	if err := sess.ClickXPath(ctx, `//*[@id="divReceita"]/div/input`, stepTimeout); err != nil {
		return fail("abrir lista de receitas", err)
	}
	var receitaXPath string
	if strings.TrimSpace(cfg.ReceitaLabel) != "" {
		receitaXPath = fmt.Sprintf(`//*[@id="divReceita"]/div/div[2]/span[text()=%q]`, cfg.ReceitaLabel)
	} else if cfg.ReceitaIndex > 0 {
		receitaXPath = fmt.Sprintf(`//*[@id="divReceita"]/div/div[2]/span[%d]`, cfg.ReceitaIndex)
	} else {
		return fail("configurar receita", fmt.Errorf("defina receitaLabel ou receitaIndex em Configurações > Portais para MG/%s", tipo))
	}
	if err := sess.ClickXPath(ctx, receitaXPath, stepTimeout); err != nil {
		return fail("selecionar receita", err)
	}

	// Step 4: Dates, period, and optional reference document.
	onStep("Preenchendo datas e período")
	if err := sess.TypeXPath(ctx, `//*[@id="dtVencimento"]`, dueDateBR, stepTimeout); err != nil {
		return fail("informar vencimento", err)
	}
	if err := sess.TypeXPath(ctx, `//*[@id="dtPagamento"]`, req.PaymentDate, stepTimeout); err != nil {
		return fail("informar data de pagamento", err)
	}

	// Periodicity selector (2nd item matches legacy flow).
	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[6]/td[3]/div/input`, stepTimeout); err != nil {
		return fail("abrir periodicidade", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[6]/td[3]/div/div[2]/span[2]`, stepTimeout); err != nil {
		return fail("selecionar periodicidade", err)
	}

	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[7]/td[2]/div/input`, stepTimeout); err != nil {
		return fail("abrir mês de referência", err)
	}
	if err := sess.ClickXPath(ctx, fmt.Sprintf(`//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[7]/td[2]/div/div[2]/span[text()=%q]`, monthName), stepTimeout); err != nil {
		return fail("selecionar mês de referência", err)
	}

	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[8]/td[2]/div/input`, stepTimeout); err != nil {
		return fail("abrir ano de referência", err)
	}
	if err := sess.ClickXPath(ctx, fmt.Sprintf(`//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[8]/td[2]/div/div[2]/span[text()=%q]`, year), stepTimeout); err != nil {
		return fail("selecionar ano de referência", err)
	}

	if tipo == model.TipoDIFAL || tipo == model.TipoST {
		doc := firstDoc(req.Guia.Notas, req.Guia.Fretes)
		if doc == "" {
			return fail("informar documento de origem", fmt.Errorf("nenhuma nota ou frete informado para MG/%s", tipo))
		}
		if err := sess.TypeXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[10]/td[2]/input`, doc, stepTimeout); err != nil {
			return fail("informar nota/frete", err)
		}
	}

	// Step 5: Value, interest/fine calculation, observation, and PDF download.
	onStep("Calculando multa e juros")
	if err := sess.TypeXPath(ctx, `//*[@id="divMultaJurosCalcular"]/table/tbody/tr[1]/td[2]/input`, valorPlain, stepTimeout); err != nil {
		return fail("informar valor principal", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="divMultaJurosCalcular"]/table/tbody/tr[2]/td[3]/a`, stepTimeout); err != nil {
		return fail("calcular multa/juros", err)
	}

	// Allow any alert triggered by the calculation to be handled.
	select {
	case <-ctx.Done():
		return fail("cancelado após cálculo", ctx.Err())
	case <-time.After(1500 * time.Millisecond):
	}

	onStep("Preenchendo observação e emitindo DAE")
	if err := sess.TypeXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[4]/tbody/tr[12]/td[2]/textarea`, req.Observation, stepTimeout); err != nil {
		return fail("preencher observação", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="containerConteudoPrincipal"]/div/form/table[5]/tbody/tr/td[1]/a`, stepTimeout); err != nil {
		return fail("gerar resumo do DAE", err)
	}
	if err := sess.ClickXPath(ctx, `//*[@id="formasPagamento"]/div[6]/button/a`, stepTimeout); err != nil {
		return fail("baixar PDF do DAE", err)
	}

	onStep("Aguardando download do PDF")
	tmpPDF, err := browser.WaitForPDF(ctx, sess.DownloadDir, beforeFiles)
	if err != nil {
		return fail("aguardar PDF", err)
	}

	destPath := rules.UniqueFilePath(req.OutputPath)
	if err := browser.MoveFile(tmpPDF, destPath); err != nil {
		return fail("salvar PDF no destino", err)
	}

	onStep("PDF salvo")
	return destPath, nil
}

func resolveConfig(tipo, rawJSON string) (Config, error) {
	base, ok := defaultConfigs[tipo]
	if !ok {
		return Config{}, fmt.Errorf("tipo de guia %q não suportado para MG (suportados: ICMS, DIFAL, ST)", tipo)
	}
	raw := strings.TrimSpace(rawJSON)
	if raw == "" || raw == "{}" {
		return base, nil
	}
	var override Config
	if err := json.Unmarshal([]byte(raw), &override); err != nil {
		return Config{}, fmt.Errorf("config_json inválido para MG/%s: %w", tipo, err)
	}
	if strings.TrimSpace(override.TipoTributo) != "" {
		base.TipoTributo = strings.TrimSpace(override.TipoTributo)
	}
	if strings.TrimSpace(override.TipoIdentificacao) != "" {
		base.TipoIdentificacao = strings.TrimSpace(override.TipoIdentificacao)
	}
	if strings.TrimSpace(override.ReceitaLabel) != "" {
		base.ReceitaLabel = strings.TrimSpace(override.ReceitaLabel)
	}
	if override.ReceitaIndex > 0 {
		base.ReceitaIndex = override.ReceitaIndex
	}
	return base, nil
}

func firstDoc(notas, fretes []string) string {
	for _, n := range notas {
		if t := strings.TrimSpace(n); t != "" {
			return t
		}
	}
	for _, f := range fretes {
		if t := strings.TrimSpace(f); t != "" {
			return t
		}
	}
	return ""
}
