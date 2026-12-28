import { Pipe, PipeTransform } from '@angular/core';

// cada ferramenta mede o uso de um jeito; a API só manda o número
const UNITS: Record<string, { one: string; many: string }> = {
  devin: { one: 'ACU', many: 'ACUs' },
  copilot: { one: 'requisição', many: 'requisições' },
  bedrock: { one: 'token', many: 'tokens' },
};

// uso no template: {{ e.tool | toolUnit: e.quantity }} vira "requisições"
@Pipe({ name: 'toolUnit' })
export class ToolUnitPipe implements PipeTransform {
  transform(tool: string, quantity: number): string {
    const unit = UNITS[tool];
    // ferramenta nova que o front ainda não conhece fica sem unidade, em vez de quebrar a tela
    if (!unit) {
      return '';
    }
    return quantity === 1 ? unit.one : unit.many;
  }
}
