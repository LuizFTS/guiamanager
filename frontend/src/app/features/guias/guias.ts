import { Component, OnInit, computed, effect, inject, signal, untracked } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { model } from '../../../../wailsjs/go/models';
import { ALL_TIPOS, WailsClient } from '../../core/wails-client';
import {
  formatCNPJ,
  formatDateBR,
  formatDuration,
  formatMoneyBRL,
  formatPeriodoBR,
  formatTimestamp,
  statusLabel,
} from '../../core/formatters';
import { GuiaForm } from './guia-form';
import { ExcelImportModal } from './excel-import-modal';

@Component({
  selector: 'app-guias',
  imports: [FormsModule, GuiaForm, ExcelImportModal],
  templateUrl: './guias.html',
  styleUrl: './guias.scss',
})
export class Guias implements OnInit {
  private readonly client = inject(WailsClient);

  protected readonly guias = signal<model.Guia[]>([]);
  protected readonly lojas = signal<model.Loja[]>([]);
  protected readonly periodos = signal<string[]>([]);
  protected readonly loading = signal(false);

  // Filters
  protected readonly search = signal('');
  protected readonly filterStatus = signal('');
  protected readonly filterPeriodo = signal('');
  protected readonly filterUF = signal('');
  protected readonly filterTipo = signal('');
  protected readonly allTipos = ALL_TIPOS;

  // Selection & drawer
  protected readonly selectedIds = signal<Set<number>>(new Set());
  protected readonly activeGuiaId = signal<number | null>(null);
  protected readonly detailPreview = signal<model.PathPreview | null>(null);
  protected readonly detailLogs = signal<model.GenerationLog[]>([]);

  // Overlays
  protected readonly formOpen = signal(false);
  protected readonly editingGuia = signal<model.Guia | null>(null);
  protected readonly importOpen = signal(false);

  protected readonly liveSteps = this.client.liveSteps;
  protected readonly batchActive = computed(() => this.client.batchProgress()?.active ?? false);

  protected readonly filteredGuias = computed(() => {
    const q = this.search().trim().toLowerCase();
    const st = this.filterStatus();
    const per = this.filterPeriodo();
    const uf = this.filterUF();
    const tp = this.filterTipo();

    return this.guias().filter((g) => {
      if (st && g.status !== st) return false;
      if (per && g.periodo !== per) return false;
      if (uf && g.uf !== uf) return false;
      if (tp && g.tipo !== tp) return false;
      if (q) {
        const hay = `${g.filial} ${g.uf} ${g.cnpj} ${g.ie} ${g.tipo} ${g.periodo}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  });

  protected readonly kpis = computed(() => {
    const all = this.guias();
    return {
      total: all.length,
      pending: all.filter((g) => g.status === 'pending').length,
      running: all.filter((g) => g.status === 'running').length,
      error: all.filter((g) => g.status === 'error').length,
      success: all.filter((g) => g.status === 'success').length,
    };
  });

  protected readonly distinctUFs = computed(() => {
    const ufs = new Set(this.guias().map((g) => g.uf));
    return Array.from(ufs).sort();
  });

  protected readonly allFilteredSelected = computed(() => {
    const rows = this.filteredGuias();
    const sel = this.selectedIds();
    return rows.length > 0 && rows.every((r) => sel.has(r.id));
  });

  protected readonly activeGuia = computed(() => {
    const id = this.activeGuiaId();
    if (id === null) return null;
    return this.guias().find((g) => g.id === id) ?? null;
  });

  protected readonly selectedCount = computed(() => this.selectedIds().size);

  protected readonly formatMoneyBRL = formatMoneyBRL;
  protected readonly formatPeriodoBR = formatPeriodoBR;
  protected readonly formatDateBR = formatDateBR;
  protected readonly formatCNPJ = formatCNPJ;
  protected readonly formatTimestamp = formatTimestamp;
  protected readonly formatDuration = formatDuration;
  protected readonly statusLabel = statusLabel;

  constructor() {
    // Apply live per-guia status events immediately without full table reloads.
    effect(() => {
      const ev = this.client.lastGuiaEvent();
      if (!ev) return;
      untracked(() => {
        this.guias.update((list) =>
          list.map((g) =>
            g.id === ev.guiaId
              ? model.Guia.createFrom({
                  ...g,
                  status: ev.status,
                  pdfPath: ev.pdfPath || (ev.status === 'running' ? '' : g.pdfPath),
                  lastError: ev.error,
                  generatedAt: ev.status === 'success' ? ev.updatedAt : g.generatedAt,
                })
              : g
          )
        );
        if (this.activeGuiaId() === ev.guiaId && ev.status !== 'running') {
          void this.loadDrawerDetails(ev.guiaId);
        }
      });
    });

    // Reload after batch completion for authoritative DB state.
    effect(() => {
      const version = this.client.dataVersion();
      if (version === 0) return;
      untracked(() => void this.reload());
    });
  }

  ngOnInit(): void {
    void this.reload();
  }

  protected async reload(): Promise<void> {
    if (!this.client.isDesktopRuntime) return;
    this.loading.set(true);
    try {
      const [guias, lojas, periodos] = await Promise.all([
        this.client.listGuias(),
        this.client.listLojas(),
        this.client.listPeriodos(),
      ]);
      this.guias.set(guias);
      this.lojas.set(lojas);
      this.periodos.set(periodos);

      // Prune selection of deleted IDs.
      const validIds = new Set(guias.map((g) => g.id));
      this.selectedIds.update((prev) => {
        const next = new Set<number>();
        for (const id of prev) {
          if (validIds.has(id)) next.add(id);
        }
        return next;
      });

      const activeId = this.activeGuiaId();
      if (activeId !== null && !validIds.has(activeId)) {
        this.activeGuiaId.set(null);
      } else if (activeId !== null) {
        void this.loadDrawerDetails(activeId);
      }
    } catch (err) {
      this.client.notifyError(err);
    } finally {
      this.loading.set(false);
    }
  }

  protected toggleStatusFilter(status: string): void {
    this.filterStatus.update((curr) => (curr === status ? '' : status));
  }

  protected toggleRow(id: number): void {
    this.selectedIds.update((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  protected toggleAllFiltered(): void {
    const rows = this.filteredGuias();
    const allSelected = this.allFilteredSelected();
    this.selectedIds.update((prev) => {
      const next = new Set(prev);
      if (allSelected) {
        for (const r of rows) next.delete(r.id);
      } else {
        for (const r of rows) next.add(r.id);
      }
      return next;
    });
  }

  protected selectByStatus(status: string): void {
    const ids = this.guias()
      .filter((g) => g.status === status)
      .map((g) => g.id);
    this.selectedIds.set(new Set(ids));
    if (ids.length === 0) {
      this.client.notify('info', `Nenhuma guia com status "${statusLabel(status)}".`);
    }
  }

  protected clearSelection(): void {
    this.selectedIds.set(new Set());
  }

  protected async openDrawer(guia: model.Guia): Promise<void> {
    if (this.activeGuiaId() === guia.id) {
      this.activeGuiaId.set(null);
      return;
    }
    this.activeGuiaId.set(guia.id);
    await this.loadDrawerDetails(guia.id);
  }

  private async loadDrawerDetails(guiaId: number): Promise<void> {
    try {
      const [preview, logs] = await Promise.all([
        this.client.previewOutputPath('', '', guiaId),
        this.client.listLogs({ guiaId, limit: 8 }),
      ]);
      if (this.activeGuiaId() === guiaId) {
        this.detailPreview.set(preview);
        this.detailLogs.set(logs);
      }
    } catch {
      // Keep drawer usable even if preview fails.
    }
  }

  protected openNewGuia(): void {
    this.editingGuia.set(null);
    this.formOpen.set(true);
  }

  protected openEditGuia(guia: model.Guia, event?: Event): void {
    event?.stopPropagation();
    this.editingGuia.set(guia);
    this.formOpen.set(true);
  }

  protected async onGuiaSaved(guia: model.Guia): Promise<void> {
    this.formOpen.set(false);
    await this.reload();
    this.activeGuiaId.set(guia.id);
    void this.loadDrawerDetails(guia.id);
  }

  protected async onExcelImported(): Promise<void> {
    this.importOpen.set(false);
    await this.reload();
  }

  protected async generateSelected(): Promise<void> {
    const ids = Array.from(this.selectedIds());
    if (ids.length === 0) {
      this.client.notify('info', 'Selecione pelo menos uma guia para gerar.');
      return;
    }
    try {
      await this.client.startGeneration(ids);
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async generateSingle(guia: model.Guia, event?: Event): Promise<void> {
    event?.stopPropagation();
    try {
      await this.client.startGeneration([guia.id]);
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async deleteSingle(guia: model.Guia, event?: Event): Promise<void> {
    event?.stopPropagation();
    if (!confirm(`Excluir a guia ${guia.tipo} da filial ${guia.filial} (${formatPeriodoBR(guia.periodo)})?`)) {
      return;
    }
    try {
      await this.client.deleteGuias([guia.id]);
      this.client.notify('success', 'Guia excluída.');
      await this.reload();
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async deleteSelected(): Promise<void> {
    const ids = Array.from(this.selectedIds());
    if (ids.length === 0) return;
    if (!confirm(`Excluir ${ids.length} guia(s) selecionada(s)?`)) {
      return;
    }
    try {
      await this.client.deleteGuias(ids);
      this.client.notify('success', `${ids.length} guia(s) excluída(s).`);
      this.selectedIds.set(new Set());
      await this.reload();
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async openPDF(path: string, event?: Event): Promise<void> {
    event?.stopPropagation();
    try {
      await this.client.openPath(path);
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async openFolder(path: string, event?: Event): Promise<void> {
    event?.stopPropagation();
    try {
      await this.client.openContainingFolder(path);
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async copyText(text: string): Promise<void> {
    try {
      await navigator.clipboard.writeText(text);
      this.client.notify('info', 'Texto copiado.');
    } catch {
      this.client.notify('error', 'Não foi possível copiar o texto.');
    }
  }

  protected liveStepFor(id: number): string {
    return this.liveSteps()[id] ?? '';
  }
}
