import { Component, ElementRef, computed, inject, input, model, output, signal } from '@angular/core';

@Component({
  selector: 'app-developer-select',
  templateUrl: './developer-select.html',
  styleUrl: './developer-select.css',
  host: { '(document:click)': 'onDocumentClick($event)' },
})
export class DeveloperSelect {
  private readonly el = inject(ElementRef<HTMLElement>);

  // valor ligado ao pai com [(value)], aceita texto livre além da lista
  readonly value = model('');
  readonly options = input<string[]>([]);
  readonly opened = output<void>();

  protected readonly open = signal(false);
  protected readonly active = signal(-1);

  // filtra pelo que foi digitado, sem diferenciar maiúscula
  protected readonly filtered = computed(() => {
    const term = this.value().trim().toLowerCase();
    return this.options().filter((dev) => dev.toLowerCase().includes(term));
  });

  protected show() {
    if (!this.open()) {
      this.open.set(true);
      this.active.set(-1);
      this.opened.emit();
    }
  }

  protected close() {
    this.open.set(false);
  }

  protected toggle() {
    if (this.open()) {
      this.close();
    } else {
      this.show();
    }
  }

  protected onInput(text: string) {
    this.value.set(text);
    this.show();
    this.active.set(-1);
  }

  protected choose(dev: string) {
    this.value.set(dev);
    this.close();
  }

  protected onKeydown(event: KeyboardEvent) {
    const total = this.filtered().length;

    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault();
        this.show();
        if (total > 0) {
          this.active.update((i) => (i + 1) % total);
        }
        break;
      case 'ArrowUp':
        event.preventDefault();
        if (total > 0) {
          this.active.update((i) => (i <= 0 ? total - 1 : i - 1));
        }
        break;
      case 'Enter':
        // com um item destacado, o Enter escolhe ele em vez de enviar o form
        if (this.open() && this.active() >= 0) {
          event.preventDefault();
          this.choose(this.filtered()[this.active()]);
        }
        break;
      case 'Escape':
      case 'Tab':
        this.close();
        break;
    }
  }

  // fecha a lista ao clicar fora do componente
  protected onDocumentClick(event: MouseEvent) {
    if (!this.el.nativeElement.contains(event.target as Node)) {
      this.close();
    }
  }
}
