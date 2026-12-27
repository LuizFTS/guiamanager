import { Component, OnDestroy, OnInit, inject, output, signal } from '@angular/core';
import { model } from '../../../../wailsjs/go/models';
import { OnFileDrop, OnFileDropOff } from '../../../../wailsjs/runtime/runtime';
import { WailsClient } from '../../core/wails-client';
import { formatDateBR, formatMoneyBRL, formatPeriodoBR, statusLabel } from '../../core/formatters';

@Component({
  selector: 'app-excel-import-modal',
  templateUrl: './excel-import-modal.html',
  styleUrl: './excel-import-modal.scss',
})
export class ExcelImportModal implements OnInit, OnDestroy {
  private readonly client = inject(WailsClient);

  readonly closed = output<void>();
  readonly imported = output<model.ImportCommitResult>();

  protected readonly loading = signal(false);
  protected readonly committing = signal(false);
  protected readonly dragActive = signal(false);
  protected readonly error = signal('');
  protected readonly preview = signal<model.ImportPreview | null>(null);

  protected readonly formatMoneyBRL = formatMoneyBRL;
  protected readonly formatPeriodoBR = formatPeriodoBR;
  protected readonly formatDateBR = formatDateBR;
  protected readonly statusLabel = statusLabel;

  ngOnInit(): void {
    if (this.client.isDesktopRuntime) {
      OnFileDrop((_x, _y, paths) => {
        this.dragActive.set(false);
        if (paths && paths.length > 0) {
          void this.loadFile(paths[0]);
        }
      }, true);
    }
  }

  ngOnDestroy(): void {
    if (this.client.isDesktopRuntime) {
      OnFileDropOff();
    }
  }

  protected async pickFile(): Promise<void> {
    this.error.set('');
    try {
      const path = await this.client.selectExcelFile();
      if (path) {
        await this.loadFile(path);
      }
    } catch (err) {
      this.error.set(err instanceof Error ? err.message : String(err));
    }
  }

  protected async loadFile(path: string): Promise<void> {
    this.error.set('');
    this.loading.set(true);
    try {
      const result = await this.client.previewExcel(path);
      this.preview.set(result);
    } catch (err) {
      this.preview.set(null);
      this.error.set(err instanceof Error ? err.message : String(err));
    } finally {
      this.loading.set(false);
    }
  }

  protected async confirmImport(): Promise<void> {
    const current = this.preview();
    if (!current || current.validCount === 0) return;

    const validRows = current.rows.filter((r) => r.status === 'valid');
    this.committing.set(true);
    this.error.set('');
    try {
      const result = await this.client.commitExcelImport(validRows);
      this.client.notify(
        'success',
        `${result.inserted} guia(s) importada(s)${result.skipped > 0 ? ` (${result.skipped} ignorada(s))` : ''}.`
      );
      this.imported.emit(result);
    } catch (err) {
      this.error.set(err instanceof Error ? err.message : String(err));
    } finally {
      this.committing.set(false);
    }
  }

  protected reset(): void {
    this.preview.set(null);
    this.error.set('');
  }
}
