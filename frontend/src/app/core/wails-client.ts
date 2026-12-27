import { Injectable, NgZone, inject, signal } from '@angular/core';
import {
  CancelGeneration,
  CommitExcelImport,
  CreateGuia,
  DeleteGuias,
  DeleteLoja,
  DeletePortal,
  GetAppInfo,
  GetSettings,
  IsGenerating,
  ListGuias,
  ListLogs,
  ListLojas,
  ListPeriodos,
  ListPortals,
  OpenContainingFolder,
  OpenPath,
  PreviewExcel,
  PreviewOutputPath,
  SaveLoja,
  SavePortal,
  SaveSettings,
  SelectBrowserBinary,
  SelectExcelFile,
  SelectFolder,
  StartGeneration,
  UpdateGuia,
} from '../../../wailsjs/go/main/App';
import { model } from '../../../wailsjs/go/models';
import { EventsOn } from '../../../wailsjs/runtime/runtime';
import { errorMessage } from './formatters';

export interface GenerationEvent {
  guiaId: number;
  status: 'pending' | 'running' | 'success' | 'error';
  step: string;
  pdfPath: string;
  error: string;
  updatedAt: string;
}

export interface BatchProgress {
  total: number;
  completed: number;
  succeeded: number;
  failed: number;
  cancelled: boolean;
  elapsedMs: number;
  active: boolean;
}

export interface ToastMessage {
  id: number;
  kind: 'success' | 'error' | 'info';
  text: string;
}

export const ALL_TIPOS = ['ICMS', 'DIFAL', 'ST', 'ICAN', 'ICAU', 'FOT'] as const;

@Injectable({ providedIn: 'root' })
export class WailsClient {
  private readonly zone = inject(NgZone);
  private toastCounter = 0;

  private readonly _appInfo = signal<model.AppInfo>({
    name: 'GuiaManager',
    version: '0.1.0',
    os: 'windows',
    dataDir: '',
    supportedStates: ['MG'],
  });
  readonly appInfo = this._appInfo.asReadonly();

  private readonly _batchProgress = signal<BatchProgress | null>(null);
  readonly batchProgress = this._batchProgress.asReadonly();

  private readonly _lastGuiaEvent = signal<GenerationEvent | null>(null);
  readonly lastGuiaEvent = this._lastGuiaEvent.asReadonly();

  private readonly _liveSteps = signal<Record<number, string>>({});
  readonly liveSteps = this._liveSteps.asReadonly();

  private readonly _toasts = signal<ToastMessage[]>([]);
  readonly toasts = this._toasts.asReadonly();

  private readonly _dataVersion = signal(0);
  readonly dataVersion = this._dataVersion.asReadonly();

  private eventsInitialized = false;

  get isDesktopRuntime(): boolean {
    return typeof window !== 'undefined' && 'go' in window;
  }

  init(): void {
    if (this.eventsInitialized || !this.isDesktopRuntime) {
      return;
    }
    this.eventsInitialized = true;

    void GetAppInfo()
      .then((info) => this._appInfo.set(info))
      .catch(() => {});

    void IsGenerating()
      .then((active) => {
        if (active) {
          this._batchProgress.set({
            total: 0,
            completed: 0,
            succeeded: 0,
            failed: 0,
            cancelled: false,
            elapsedMs: 0,
            active: true,
          });
        }
      })
      .catch(() => {});

    EventsOn('guia:updated', (ev: GenerationEvent) => {
      this.zone.run(() => {
        this._lastGuiaEvent.set(ev);
        this._liveSteps.update((map) => {
          const next = { ...map };
          if (ev.status === 'running' && ev.step) {
            next[ev.guiaId] = ev.step;
          } else {
            delete next[ev.guiaId];
          }
          return next;
        });
      });
    });

    EventsOn('batch:progress', (prog: BatchProgress) => {
      this.zone.run(() => {
        this._batchProgress.set(prog);
      });
    });

    EventsOn('batch:done', (prog: BatchProgress) => {
      this.zone.run(() => {
        this._batchProgress.set({ ...prog, active: false });
        this._dataVersion.update((v) => v + 1);
        if (prog.cancelled) {
          this.notify('info', `Geração cancelada (${prog.succeeded} concluída(s), ${prog.failed} não finalizada(s)).`);
        } else if (prog.failed > 0) {
          this.notify('error', `Lote finalizado: ${prog.succeeded} concluída(s) e ${prog.failed} com erro.`);
        } else {
          this.notify('success', `Todas as ${prog.succeeded} guia(s) foram geradas com sucesso.`);
        }
      });
    });
  }

  dismissBatchSummary(): void {
    const current = this._batchProgress();
    if (current && !current.active) {
      this._batchProgress.set(null);
    }
  }

  notify(kind: ToastMessage['kind'], text: string): void {
    const id = ++this.toastCounter;
    this._toasts.update((list) => [...list.slice(-3), { id, kind, text }]);
    setTimeout(() => this.dismissToast(id), kind === 'error' ? 6000 : 3800);
  }

  notifyError(err: unknown): void {
    this.notify('error', errorMessage(err));
  }

  dismissToast(id: number): void {
    this._toasts.update((list) => list.filter((t) => t.id !== id));
  }

  // Guias
  listGuias(filter: Partial<model.GuiaFilter> = {}): Promise<model.Guia[]> {
    const req = new model.GuiaFilter({
      search: filter.search ?? '',
      uf: filter.uf ?? '',
      periodo: filter.periodo ?? '',
      tipo: filter.tipo ?? '',
      status: filter.status ?? '',
    });
    return ListGuias(req);
  }

  listPeriodos(): Promise<string[]> {
    return ListPeriodos();
  }

  createGuia(input: model.GuiaInput): Promise<model.Guia> {
    return CreateGuia(input);
  }

  updateGuia(input: model.GuiaInput): Promise<model.Guia> {
    return UpdateGuia(input);
  }

  deleteGuias(ids: number[]): Promise<number> {
    return DeleteGuias(ids);
  }

  // Excel
  selectExcelFile(): Promise<string> {
    return SelectExcelFile();
  }

  previewExcel(path: string): Promise<model.ImportPreview> {
    return PreviewExcel(path);
  }

  commitExcelImport(rows: model.ImportPreviewRow[]): Promise<model.ImportCommitResult> {
    return CommitExcelImport(rows);
  }

  // Generation
  startGeneration(ids: number[]): Promise<void> {
    return StartGeneration(ids);
  }

  cancelGeneration(): Promise<void> {
    return CancelGeneration();
  }

  // Lojas
  listLojas(): Promise<model.Loja[]> {
    return ListLojas();
  }

  saveLoja(input: model.LojaInput): Promise<model.Loja> {
    return SaveLoja(input);
  }

  deleteLoja(id: number): Promise<void> {
    return DeleteLoja(id);
  }

  // Portals
  listPortals(): Promise<model.PortalConfig[]> {
    return ListPortals();
  }

  savePortal(input: model.PortalConfigInput): Promise<model.PortalConfig> {
    return SavePortal(input);
  }

  deletePortal(id: number): Promise<void> {
    return DeletePortal(id);
  }

  // Settings
  getSettings(): Promise<model.AppSettings> {
    return GetSettings();
  }

  saveSettings(settings: model.AppSettings): Promise<model.AppSettings> {
    return SaveSettings(settings);
  }

  previewOutputPath(dirTpl: string, fileTpl: string, guiaId = 0): Promise<model.PathPreview> {
    return PreviewOutputPath(dirTpl, fileTpl, guiaId);
  }

  // Logs & OS helpers
  listLogs(filter: Partial<model.LogFilter> = {}): Promise<model.GenerationLog[]> {
    const req = new model.LogFilter({
      search: filter.search ?? '',
      status: filter.status ?? '',
      guiaId: filter.guiaId ?? 0,
      limit: filter.limit ?? 200,
    });
    return ListLogs(req);
  }

  openPath(path: string): Promise<void> {
    return OpenPath(path);
  }

  openContainingFolder(path: string): Promise<void> {
    return OpenContainingFolder(path);
  }

  selectFolder(): Promise<string> {
    return SelectFolder();
  }

  selectBrowserBinary(): Promise<string> {
    return SelectBrowserBinary();
  }
}
