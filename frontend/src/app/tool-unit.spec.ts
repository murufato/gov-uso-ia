import { ToolUnitPipe } from './tool-unit';

describe('ToolUnitPipe', () => {
  const pipe = new ToolUnitPipe();

  it('usa a unidade de cada ferramenta no plural', () => {
    expect(pipe.transform('devin', 12.5)).toBe('ACUs');
    expect(pipe.transform('copilot', 3)).toBe('requisições');
    expect(pipe.transform('bedrock', 1500)).toBe('tokens');
  });

  it('usa o singular quando a quantidade é 1', () => {
    expect(pipe.transform('copilot', 1)).toBe('requisição');
  });

  it('devolve vazio para ferramenta desconhecida', () => {
    expect(pipe.transform('outra', 5)).toBe('');
  });
});
