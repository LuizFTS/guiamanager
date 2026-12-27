import { Component, OnInit, inject, signal } from '@angular/core';
import { FormField, form, max, min, required, submit, validate } from '@angular/forms/signals';
import { model } from '../../../../wailsjs/go/models';
import { ALL_TIPOS, WailsClient } from '../../core/wails-client';
import { formatCNPJ } from '../../core/formatters';

type SettingsTab = 'lojas' | 'portais' | 'automacao';

const TEMPLATE_VARS = [
  '{{filial}}',
  '{{ano}}',
  '{{mes}}',
  '{{tipo}}',
  '{{tipo_destino}}',
  '{{tipo_arquivo}}',
  '{{uf}}',
  '{{cnpj}}',
  '{{ie}}',
];

@Component({
  selector: 'app-configuracoes',
  imports: [FormField],
  templateUrl: './configuracoes.html',
  styleUrl: './configuracoes.scss',
})
export class Configuracoes implements OnInit {
  private readonly client = inject(WailsClient);

  protected readonly tab = signal<SettingsTab>('lojas');
  protected readonly tipos = ALL_TIPOS;
  protected readonly templateVars = TEMPLATE_VARS;
  protected readonly formatCNPJ = formatCNPJ;
  protected readonly appInfo = this.client.appInfo;

  // Lists
  protected readonly lojas = signal<model.Loja[]>([]);
  protected readonly portals = signal<model.PortalConfig[]>([]);

  // Loja slide-over (Signal Form)
  protected readonly lojaDrawerOpen = signal(false);
  protected readonly editingLojaId = signal(0);
  protected readonly lojaError = signal('');
  protected readonly lojaModel = signal({
    filial: '',
    uf: 'MG',
    cnpj: '',
    ie: '',
    municipioCodigo: '',
    extraJson: '{}',
    active: true,
  });
  protected readonly lojaForm = form(this.lojaModel, (s) => {
    required(s.filial, { message: 'Filial é obrigatória.' });
    required(s.uf, { message: 'UF é obrigatória.' });
    required(s.cnpj, { message: 'CNPJ é obrigatório.' });
    required(s.ie, { message: 'IE é obrigatória.' });
    validate(s.extraJson, ({ value }) => {
      const raw = value().trim();
      if (!raw) return undefined;
      try {
        JSON.parse(raw);
        return undefined;
      } catch {
        return { kind: 'json', message: 'JSON inválido.' };
      }
    });
  });

  // Portal slide-over (Signal Form)
  protected readonly portalDrawerOpen = signal(false);
  protected readonly editingPortalId = signal(0);
  protected readonly portalError = signal('');
  protected readonly portalModel = signal({
    uf: 'MG',
    tipoGuia: 'ICMS',
    url: '',
    configJson: '{}',
    active: true,
  });
  protected readonly portalForm = form(this.portalModel, (s) => {
    required(s.uf, { message: 'UF é obrigatória.' });
    required(s.tipoGuia, { message: 'Tipo é obrigatório.' });
    required(s.url, { message: 'URL é obrigatória.' });
    validate(s.configJson, ({ value }) => {
      const raw = value().trim();
      if (!raw) return undefined;
      try {
        JSON.parse(raw);
        return undefined;
      } catch {
        return { kind: 'json', message: 'JSON inválido.' };
      }
    });
  });

  // General & Paths settings (Signal Form)
  protected readonly savingSettings = signal(false);
  protected readonly settingsError = signal('');
  protected readonly pathPreview = signal<model.PathPreview | null>(null);
  protected readonly settingsModel = signal({
    outputDirTemplate: '',
    outputFileTemplate: '',
    browserHeadless: true,
    browserPath: '',
    maxConcurrency: 2,
    jobTimeoutSeconds: 120,
    paymentCutoffHour: 9,
  });
  protected readonly settingsForm = form(this.settingsModel, (s) => {
    required(s.outputDirTemplate, { message: 'Informe o template de pasta.' });
    required(s.outputFileTemplate, { message: 'Informe o template de arquivo.' });
    min(s.maxConcurrency, 1, { message: 'Mínimo 1.' });
    max(s.maxConcurrency, 8, { message: 'Máximo 8.' });
    min(s.jobTimeoutSeconds, 30, { message: 'Mínimo 30s.' });
    max(s.jobTimeoutSeconds, 900, { message: 'Máximo 900s.' });
    min(s.paymentCutoffHour, 0, { message: 'Entre 0 e 23.' });
    max(s.paymentCutoffHour, 23, { message: 'Entre 0 e 23.' });
  });

  ngOnInit(): void {
    void this.loadAll();
  }

  private async loadAll(): Promise<void> {
    if (!this.client.isDesktopRuntime) return;
    try {
      const [lojas, portals, settings] = await Promise.all([
        this.client.listLojas(),
        this.client.listPortals(),
        this.client.getSettings(),
      ]);
      this.lojas.set(lojas);
      this.portals.set(portals);
      this.settingsModel.set({
        outputDirTemplate: settings.outputDirTemplate,
        outputFileTemplate: settings.outputFileTemplate,
        browserHeadless: settings.browserHeadless,
        browserPath: settings.browserPath,
        maxConcurrency: settings.maxConcurrency,
        jobTimeoutSeconds: settings.jobTimeoutSeconds,
        paymentCutoffHour: settings.paymentCutoffHour,
      });
      await this.refreshPreview();
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  // Lojas
  protected openNewLoja(): void {
    this.editingLojaId.set(0);
    this.lojaError.set('');
    this.lojaModel.set({
      filial: '',
      uf: 'MG',
      cnpj: '',
      ie: '',
      municipioCodigo: '',
      extraJson: '{}',
      active: true,
    });
    this.lojaDrawerOpen.set(true);
  }

  protected openEditLoja(loja: model.Loja): void {
    this.editingLojaId.set(loja.id);
    this.lojaError.set('');
    this.lojaModel.set({
      filial: loja.filial,
      uf: loja.uf,
      cnpj: loja.cnpj,
      ie: loja.ie,
      municipioCodigo: loja.municipioCodigo,
      extraJson: loja.extraJson || '{}',
      active: loja.active,
    });
    this.lojaDrawerOpen.set(true);
  }

  protected async saveLoja(): Promise<void> {
    this.lojaError.set('');
    await submit(this.lojaForm, async () => {
      const v = this.lojaModel();
      try {
        await this.client.saveLoja(
          new model.LojaInput({
            id: this.editingLojaId(),
            filial: v.filial,
            uf: v.uf,
            cnpj: v.cnpj,
            ie: v.ie,
            municipioCodigo: v.municipioCodigo,
            extraJson: v.extraJson || '{}',
            active: v.active,
          })
        );
        this.lojaDrawerOpen.set(false);
        this.client.notify('success', 'Loja salva com sucesso.');
        this.lojas.set(await this.client.listLojas());
      } catch (err) {
        this.lojaError.set(err instanceof Error ? err.message : String(err));
      }
    });
  }

  protected async removeLoja(loja: model.Loja): Promise<void> {
    if (!confirm(`Excluir a filial ${loja.filial} (${loja.uf})?`)) return;
    try {
      await this.client.deleteLoja(loja.id);
      this.client.notify('success', 'Loja excluída.');
      this.lojas.set(await this.client.listLojas());
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  // Portals
  protected openNewPortal(): void {
    this.editingPortalId.set(0);
    this.portalError.set('');
    this.portalModel.set({
      uf: 'MG',
      tipoGuia: 'ICMS',
      url: '',
      configJson: '{}',
      active: true,
    });
    this.portalDrawerOpen.set(true);
  }

  protected openEditPortal(portal: model.PortalConfig): void {
    this.editingPortalId.set(portal.id);
    this.portalError.set('');
    this.portalModel.set({
      uf: portal.uf,
      tipoGuia: portal.tipoGuia,
      url: portal.url,
      configJson: portal.configJson || '{}',
      active: portal.active,
    });
    this.portalDrawerOpen.set(true);
  }

  protected async savePortal(): Promise<void> {
    this.portalError.set('');
    await submit(this.portalForm, async () => {
      const v = this.portalModel();
      try {
        await this.client.savePortal(
          new model.PortalConfigInput({
            id: this.editingPortalId(),
            uf: v.uf,
            tipoGuia: v.tipoGuia,
            url: v.url,
            configJson: v.configJson || '{}',
            active: v.active,
          })
        );
        this.portalDrawerOpen.set(false);
        this.client.notify('success', 'Portal salvo com sucesso.');
        this.portals.set(await this.client.listPortals());
      } catch (err) {
        this.portalError.set(err instanceof Error ? err.message : String(err));
      }
    });
  }

  protected async removePortal(portal: model.PortalConfig): Promise<void> {
    if (!confirm(`Excluir configuração do portal ${portal.uf} / ${portal.tipoGuia}?`)) return;
    try {
      await this.client.deletePortal(portal.id);
      this.client.notify('success', 'Portal excluído.');
      this.portals.set(await this.client.listPortals());
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  // Settings & Path Templates
  protected insertVar(target: 'dir' | 'file', token: string): void {
    this.settingsModel.update((m) =>
      target === 'dir'
        ? { ...m, outputDirTemplate: `${m.outputDirTemplate}${token}` }
        : { ...m, outputFileTemplate: `${m.outputFileTemplate}${token}` }
    );
    void this.refreshPreview();
  }

  protected async pickBaseFolder(): Promise<void> {
    try {
      const dir = await this.client.selectFolder();
      if (dir) {
        this.settingsModel.update((m) => ({
          ...m,
          outputDirTemplate: `${dir}\\Loja {{filial}}\\{{ano}}\\{{tipo_destino}}\\{{mes}}-{{ano}}`,
        }));
        await this.refreshPreview();
      }
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async pickBrowser(): Promise<void> {
    try {
      const path = await this.client.selectBrowserBinary();
      if (path) {
        this.settingsModel.update((m) => ({ ...m, browserPath: path }));
      }
    } catch (err) {
      this.client.notifyError(err);
    }
  }

  protected async refreshPreview(): Promise<void> {
    if (!this.client.isDesktopRuntime) return;
    const m = this.settingsModel();
    if (!m.outputDirTemplate.trim() || !m.outputFileTemplate.trim()) return;
    try {
      const preview = await this.client.previewOutputPath(m.outputDirTemplate, m.outputFileTemplate, 0);
      this.pathPreview.set(preview);
    } catch {
      // Ignore transient preview errors while typing.
    }
  }

  protected async saveSettings(): Promise<void> {
    this.settingsError.set('');
    await submit(this.settingsForm, async () => {
      this.savingSettings.set(true);
      try {
        const v = this.settingsModel();
        const saved = await this.client.saveSettings(
          new model.AppSettings({
            outputDirTemplate: v.outputDirTemplate,
            outputFileTemplate: v.outputFileTemplate,
            browserHeadless: v.browserHeadless,
            browserPath: v.browserPath,
            maxConcurrency: Number(v.maxConcurrency),
            jobTimeoutSeconds: Number(v.jobTimeoutSeconds),
            paymentCutoffHour: Number(v.paymentCutoffHour),
          })
        );
        this.settingsModel.set({
          outputDirTemplate: saved.outputDirTemplate,
          outputFileTemplate: saved.outputFileTemplate,
          browserHeadless: saved.browserHeadless,
          browserPath: saved.browserPath,
          maxConcurrency: saved.maxConcurrency,
          jobTimeoutSeconds: saved.jobTimeoutSeconds,
          paymentCutoffHour: saved.paymentCutoffHour,
        });
        await this.refreshPreview();
        this.client.notify('success', 'Configurações salvas.');
      } catch (err) {
        this.settingsError.set(err instanceof Error ? err.message : String(err));
      } finally {
        this.savingSettings.set(false);
      }
    });
  }
}
