export namespace model {
	
	export class AppInfo {
	    name: string;
	    version: string;
	    os: string;
	    dataDir: string;
	    supportedStates: string[];
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.os = source["os"];
	        this.dataDir = source["dataDir"];
	        this.supportedStates = source["supportedStates"];
	    }
	}
	export class AppSettings {
	    outputDirTemplate: string;
	    outputFileTemplate: string;
	    browserHeadless: boolean;
	    browserPath: string;
	    maxConcurrency: number;
	    jobTimeoutSeconds: number;
	    paymentCutoffHour: number;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputDirTemplate = source["outputDirTemplate"];
	        this.outputFileTemplate = source["outputFileTemplate"];
	        this.browserHeadless = source["browserHeadless"];
	        this.browserPath = source["browserPath"];
	        this.maxConcurrency = source["maxConcurrency"];
	        this.jobTimeoutSeconds = source["jobTimeoutSeconds"];
	        this.paymentCutoffHour = source["paymentCutoffHour"];
	    }
	}
	export class GenerationLog {
	    id: number;
	    guiaId: number;
	    filial: string;
	    uf: string;
	    tipo: string;
	    periodo: string;
	    startedAt: string;
	    finishedAt: string;
	    durationMs: number;
	    status: string;
	    pdfPath: string;
	    errorMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerationLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.guiaId = source["guiaId"];
	        this.filial = source["filial"];
	        this.uf = source["uf"];
	        this.tipo = source["tipo"];
	        this.periodo = source["periodo"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.durationMs = source["durationMs"];
	        this.status = source["status"];
	        this.pdfPath = source["pdfPath"];
	        this.errorMessage = source["errorMessage"];
	    }
	}
	export class Guia {
	    id: number;
	    lojaId: number;
	    filial: string;
	    uf: string;
	    cnpj: string;
	    ie: string;
	    periodo: string;
	    vencimento: string;
	    tipo: string;
	    valorCentavos: number;
	    fcpCentavos: number;
	    notas: string[];
	    fretes: string[];
	    status: string;
	    pdfPath: string;
	    lastError: string;
	    generatedAt: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Guia(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lojaId = source["lojaId"];
	        this.filial = source["filial"];
	        this.uf = source["uf"];
	        this.cnpj = source["cnpj"];
	        this.ie = source["ie"];
	        this.periodo = source["periodo"];
	        this.vencimento = source["vencimento"];
	        this.tipo = source["tipo"];
	        this.valorCentavos = source["valorCentavos"];
	        this.fcpCentavos = source["fcpCentavos"];
	        this.notas = source["notas"];
	        this.fretes = source["fretes"];
	        this.status = source["status"];
	        this.pdfPath = source["pdfPath"];
	        this.lastError = source["lastError"];
	        this.generatedAt = source["generatedAt"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class GuiaFilter {
	    search: string;
	    uf: string;
	    periodo: string;
	    tipo: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new GuiaFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.search = source["search"];
	        this.uf = source["uf"];
	        this.periodo = source["periodo"];
	        this.tipo = source["tipo"];
	        this.status = source["status"];
	    }
	}
	export class GuiaInput {
	    id: number;
	    lojaId: number;
	    periodo: string;
	    vencimento: string;
	    tipo: string;
	    valor: string;
	    fcp: string;
	    notas: string[];
	    fretes: string[];
	
	    static createFrom(source: any = {}) {
	        return new GuiaInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lojaId = source["lojaId"];
	        this.periodo = source["periodo"];
	        this.vencimento = source["vencimento"];
	        this.tipo = source["tipo"];
	        this.valor = source["valor"];
	        this.fcp = source["fcp"];
	        this.notas = source["notas"];
	        this.fretes = source["fretes"];
	    }
	}
	export class ImportCommitResult {
	    inserted: number;
	    skipped: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportCommitResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inserted = source["inserted"];
	        this.skipped = source["skipped"];
	    }
	}
	export class ImportPreviewRow {
	    rowNumber: number;
	    status: string;
	    error: string;
	    lojaId: number;
	    filial: string;
	    uf: string;
	    periodo: string;
	    vencimento: string;
	    tipo: string;
	    valorCentavos: number;
	    fcpCentavos: number;
	    notas: string[];
	    fretes: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportPreviewRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rowNumber = source["rowNumber"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.lojaId = source["lojaId"];
	        this.filial = source["filial"];
	        this.uf = source["uf"];
	        this.periodo = source["periodo"];
	        this.vencimento = source["vencimento"];
	        this.tipo = source["tipo"];
	        this.valorCentavos = source["valorCentavos"];
	        this.fcpCentavos = source["fcpCentavos"];
	        this.notas = source["notas"];
	        this.fretes = source["fretes"];
	    }
	}
	export class ImportPreview {
	    filePath: string;
	    totalRows: number;
	    validCount: number;
	    duplicateCount: number;
	    errorCount: number;
	    rows: ImportPreviewRow[];
	
	    static createFrom(source: any = {}) {
	        return new ImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filePath = source["filePath"];
	        this.totalRows = source["totalRows"];
	        this.validCount = source["validCount"];
	        this.duplicateCount = source["duplicateCount"];
	        this.errorCount = source["errorCount"];
	        this.rows = this.convertValues(source["rows"], ImportPreviewRow);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class LogFilter {
	    search: string;
	    status: string;
	    guiaId: number;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new LogFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.search = source["search"];
	        this.status = source["status"];
	        this.guiaId = source["guiaId"];
	        this.limit = source["limit"];
	    }
	}
	export class Loja {
	    id: number;
	    filial: string;
	    uf: string;
	    cnpj: string;
	    ie: string;
	    municipioCodigo: string;
	    extraJson: string;
	    active: boolean;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Loja(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.filial = source["filial"];
	        this.uf = source["uf"];
	        this.cnpj = source["cnpj"];
	        this.ie = source["ie"];
	        this.municipioCodigo = source["municipioCodigo"];
	        this.extraJson = source["extraJson"];
	        this.active = source["active"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class LojaInput {
	    id: number;
	    filial: string;
	    uf: string;
	    cnpj: string;
	    ie: string;
	    municipioCodigo: string;
	    extraJson: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LojaInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.filial = source["filial"];
	        this.uf = source["uf"];
	        this.cnpj = source["cnpj"];
	        this.ie = source["ie"];
	        this.municipioCodigo = source["municipioCodigo"];
	        this.extraJson = source["extraJson"];
	        this.active = source["active"];
	    }
	}
	export class PathPreview {
	    dir: string;
	    fileName: string;
	    fullPath: string;
	    observation: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new PathPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.fileName = source["fileName"];
	        this.fullPath = source["fullPath"];
	        this.observation = source["observation"];
	        this.error = source["error"];
	    }
	}
	export class PortalConfig {
	    id: number;
	    uf: string;
	    tipoGuia: string;
	    url: string;
	    configJson: string;
	    active: boolean;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PortalConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uf = source["uf"];
	        this.tipoGuia = source["tipoGuia"];
	        this.url = source["url"];
	        this.configJson = source["configJson"];
	        this.active = source["active"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class PortalConfigInput {
	    id: number;
	    uf: string;
	    tipoGuia: string;
	    url: string;
	    configJson: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PortalConfigInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uf = source["uf"];
	        this.tipoGuia = source["tipoGuia"];
	        this.url = source["url"];
	        this.configJson = source["configJson"];
	        this.active = source["active"];
	    }
	}

}

