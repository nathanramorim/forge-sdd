'use strict';

const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const os = require('os');
const path = require('path');

const { avisarOutrasVersoes } = require('../bin/run.js');

const ATUAL = '5.3.5-beta';

function stderrFalso() {
  const linhas = [];
  return { linhas, write: (s) => { linhas.push(s); } };
}

const temporarias = [];
test.after(() => {
  for (const d of temporarias) {
    fs.rmSync(d, { recursive: true, force: true });
  }
});

function cacheCom(...versoes) {
  const base = fs.mkdtempSync(path.join(os.tmpdir(), 'forge-cache-'));
  temporarias.push(base);
  for (const v of versoes) {
    fs.mkdirSync(path.join(base, v));
  }
  return base;
}

test('com outra versão no cache, avisa e grava o marcador', () => {
  const base = cacheCom(ATUAL, '5.3.1-beta', '5.3.4-beta', 'tmp', 'notas');
  const err = stderrFalso();

  avisarOutrasVersoes(base, ATUAL, err);

  assert.strictEqual(err.linhas.length, 1);
  assert.strictEqual(
    err.linhas[0],
    `forge-sdd: há binários de outras versões em ${base} (5.3.1-beta, 5.3.4-beta); se uma janela ainda usa um deles, rode forge up --reiniciar\n`,
  );
  assert.ok(fs.existsSync(path.join(base, ATUAL, '.avisado-5.3.1-beta')));
  assert.ok(fs.existsSync(path.join(base, ATUAL, '.avisado-5.3.4-beta')));
  assert.ok(!fs.existsSync(path.join(base, ATUAL, '.avisado-tmp')));
  for (const v of ['5.3.1-beta', '5.3.4-beta', 'tmp', 'notas']) {
    assert.ok(fs.existsSync(path.join(base, v)), `a pasta ${v} não pode ser apagada`);
  }
});

test('com só a versão atual, não imprime nada', () => {
  const base = cacheCom(ATUAL);
  const err = stderrFalso();

  avisarOutrasVersoes(base, ATUAL, err);

  assert.deepStrictEqual(err.linhas, []);
  assert.deepStrictEqual(fs.readdirSync(path.join(base, ATUAL)), []);
});

test('na segunda execução com as mesmas versões, não imprime nada', () => {
  const base = cacheCom(ATUAL, '5.3.4-beta');
  avisarOutrasVersoes(base, ATUAL, stderrFalso());

  const err = stderrFalso();
  avisarOutrasVersoes(base, ATUAL, err);

  assert.deepStrictEqual(err.linhas, []);
});

test('versão nova no cache depois do aviso entra só ela', () => {
  const base = cacheCom(ATUAL, '5.3.4-beta');
  avisarOutrasVersoes(base, ATUAL, stderrFalso());
  fs.mkdirSync(path.join(base, '5.3.3'));

  const err = stderrFalso();
  avisarOutrasVersoes(base, ATUAL, err);

  assert.strictEqual(err.linhas.length, 1);
  assert.match(err.linhas[0], /\(5\.3\.3\);/);
});

test('pasta pai ilegível ou inexistente não lança erro', () => {
  const base = cacheCom(ATUAL, '5.3.4-beta');
  fs.chmodSync(base, 0o000);
  try {
    assert.doesNotThrow(() => avisarOutrasVersoes(base, ATUAL, stderrFalso()));
  } finally {
    fs.chmodSync(base, 0o755);
  }
  const inexistente = path.join(base, 'nao-existe');
  const err = stderrFalso();
  assert.doesNotThrow(() => avisarOutrasVersoes(inexistente, ATUAL, err));
  assert.deepStrictEqual(err.linhas, []);
});
