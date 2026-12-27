import { Component, ElementRef, computed, inject, model, signal } from '@angular/core';

import { formatMonth } from '../month-label';

const SHORT = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'];

@Component({
  selector: 'app-month-picker',
  templateUrl: './month-picker.html',
  styleUrl: './month-picker.css',
  host: {
    '(document:click)': 'onDocumentClick($event)',
    '(keydown.escape)': 'open.set(false)',
  },
})
export class MonthPicker {
  private readonly el = inject(ElementRef<HTMLElement>);

  // mês no formato YYYY-MM, o mesmo que a API recebe
  readonly value = model('');

  // mês atual em UTC, igual ao padrão da API; não existe evento depois dele
  private readonly current = new Date().toISOString().slice(0, 7);
  private readonly currentYear = Number(this.current.slice(0, 4));

  protected readonly months = SHORT;
  protected readonly open = signal(false);
  protected readonly viewYear = signal(this.currentYear);
  protected readonly canGoNext = computed(() => this.viewYear() < this.currentYear);

  protected readonly label = computed(() => (this.value() ? formatMonth(this.value()) : 'Escolha o mês'));

  protected toggle() {
    // abre mostrando o ano do mês já escolhido
    if (!this.open()) {
      this.viewYear.set(Number(this.value().slice(0, 4)) || this.currentYear);
    }
    this.open.update((o) => !o);
  }

  protected prevYear() {
    this.viewYear.update((y) => y - 1);
  }

  protected nextYear() {
    this.viewYear.update((y) => y + 1);
  }

  protected key(index: number): string {
    return `${this.viewYear()}-${String(index + 1).padStart(2, '0')}`;
  }

  protected isFuture(index: number): boolean {
    return this.key(index) > this.current;
  }

  protected isSelected(index: number): boolean {
    return this.key(index) === this.value();
  }

  protected isCurrent(index: number): boolean {
    return this.key(index) === this.current;
  }

  protected choose(index: number) {
    if (this.isFuture(index)) {
      return;
    }
    this.value.set(this.key(index));
    this.open.set(false);
  }

  // fecha o calendário ao clicar fora do componente
  protected onDocumentClick(event: MouseEvent) {
    if (!this.el.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }
}
