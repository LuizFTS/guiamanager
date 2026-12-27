import { Component, effect, inject, input, output, signal } from '@angular/core';
import { FormField, form, hidden, required, submit, validate } from '@angular/forms/signals';
import { model } from '../../../../wailsjs/go/models';
import { ALL_TIPOS, WailsClient } from '../../core/wails-client';
import {
  currentDateYYYYMMDD,
  currentPeriodoYYYYMM,
  formatMoneyInput,
  splitDocText,
} from '../../core/formatters';

interface GuiaFormModel {
  lojaId: string;
  periodo: string;
  vencimento: string;
  tipo: string;
  valor: string;
  fcp: string;
  notasText: string;
  fretesText: string;
}

@Component({
  selector: 'app-guia-form',
  imports: [FormField],
  templateUrl: './guia-form.html',
  styleUrl: './guia-form.scss',
})
export class GuiaForm {
  private readonly client = inject(WailsClient);

  readonly lojas = input.required<model.Loja[]>();
  readonly editing = input<model.Guia | null>(null);
  readonly closed = output<void>();
  readonly saved = output<model.Guia>();

  protected readonly tipos = ALL_TIPOS;
  protected readonly saving = signal(false);
  protected readonly submitError = signal('');

  protected readonly formModel = signal<GuiaFormModel>({
    lojaId: '',
    periodo: currentPeriodoYYYYMM(),
    vencimento: currentDateYYYYMMDD(),
    tipo: 'ICMS',
    valor: '',
    fcp: '',
    notasText: '',
    fretesText: '',
  });

  protected readonly guiaForm = form(this.formModel, (s) => {
    required(s.lojaId, { message: 'Selecione uma loja.' });
    required(s.periodo, { message: 'Informe o período.' });
    required(s.vencimento, { message: 'Informe a data de vencimento.' });
    required(s.tipo, { message: 'Selecione o tipo de guia.' });
    required(s.valor, { message: 'Informe o valor principal.' });

    validate(s.valor, ({ value }) => {
      const cleaned = value().replace(/R\$\s?/i, '').trim();
      if (!cleaned) return undefined;
      if (!/^\d{1,3}(\.\d{3})*(,\d{1,2})?$|^\d+(,\d{1,2}|\.\d{1,2})?$/.test(cleaned)) {
        return { kind: 'money', message: 'Use formato válido, ex.: 1234,56.' };
      }
      return undefined;
    });

    hidden(s.notasText, {
      when: ({ valueOf }) => {
        const t = valueOf(s.tipo);
        return t !== 'DIFAL' && t !== 'ST' && t !== 'ICAN';
      },
    });

    hidden(s.fretesText, {
      when: ({ valueOf }) => {
        const t = valueOf(s.tipo);
        return t !== 'DIFAL' && t !== 'ST';
      },
    });
  });

  constructor() {
    effect(() => {
      const g = this.editing();
      const lojasList = this.lojas();
      this.submitError.set('');

      if (g) {
        this.formModel.set({
          lojaId: String(g.lojaId),
          periodo: g.periodo,
          vencimento: g.vencimento,
          tipo: g.tipo,
          valor: formatMoneyInput(g.valorCentavos),
          fcp: g.fcpCentavos > 0 ? formatMoneyInput(g.fcpCentavos) : '',
          notasText: (g.notas ?? []).join(', '),
          fretesText: (g.fretes ?? []).join(', '),
        });
      } else {
        this.formModel.set({
          lojaId: lojasList.length > 0 ? String(lojasList[0].id) : '',
          periodo: currentPeriodoYYYYMM(),
          vencimento: currentDateYYYYMMDD(),
          tipo: 'ICMS',
          valor: '',
          fcp: '',
          notasText: '',
          fretesText: '',
        });
      }
    });
  }

  protected async onSubmit(): Promise<void> {
    this.submitError.set('');
    await submit(this.guiaForm, async () => {
      const v = this.formModel();
      const editing = this.editing();
      const input = new model.GuiaInput({
        id: editing?.id ?? 0,
        lojaId: Number(v.lojaId),
        periodo: v.periodo,
        vencimento: v.vencimento,
        tipo: v.tipo,
        valor: v.valor,
        fcp: v.fcp || '0',
        notas: splitDocText(v.notasText),
        fretes: splitDocText(v.fretesText),
      });

      this.saving.set(true);
      try {
        const result = editing
          ? await this.client.updateGuia(input)
          : await this.client.createGuia(input);
        this.client.notify('success', editing ? 'Guia atualizada.' : 'Guia criada.');
        this.saved.emit(result);
      } catch (err) {
        this.submitError.set(err instanceof Error ? err.message : String(err));
      } finally {
        this.saving.set(false);
      }
    });
  }
}
