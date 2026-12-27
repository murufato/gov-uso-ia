import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DeveloperSelect } from './developer-select';

describe('DeveloperSelect', () => {
  let fixture: ComponentFixture<DeveloperSelect>;
  let input: HTMLInputElement;

  beforeEach(async () => {
    await TestBed.configureTestingModule({ imports: [DeveloperSelect] }).compileComponents();
    fixture = TestBed.createComponent(DeveloperSelect);
    fixture.componentRef.setInput('options', ['dev-123', 'dev-456', 'dev-789']);
    fixture.detectChanges();
    input = fixture.nativeElement.querySelector('input');
  });

  // devolve o texto das opções visíveis na lista
  function opcoes(): string[] {
    return [...fixture.nativeElement.querySelectorAll('li[role="option"]')].map((li: HTMLElement) =>
      li.textContent!.trim(),
    );
  }

  function digitar(texto: string) {
    input.value = texto;
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  }

  it('mostra todas as opções ao focar o campo', () => {
    input.dispatchEvent(new Event('focus'));
    fixture.detectChanges();

    expect(opcoes()).toEqual(['dev-123', 'dev-456', 'dev-789']);
  });

  it('filtra as opções pelo texto digitado', () => {
    digitar('45');

    expect(opcoes()).toEqual(['dev-456']);
  });

  it('avisa quando nenhuma opção bate', () => {
    digitar('xyz');

    expect(opcoes()).toEqual([]);
    expect(fixture.nativeElement.querySelector('li.empty')).not.toBeNull();
  });

  it('escolhe a opção com seta para baixo e Enter', () => {
    digitar('dev');
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    fixture.detectChanges();

    expect(fixture.componentInstance.value()).toBe('dev-456');
    expect(opcoes()).toEqual([]);
  });
});
