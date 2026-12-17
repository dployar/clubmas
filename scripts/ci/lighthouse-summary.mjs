import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const dir = process.argv[2] ?? 'lighthouse';
const groups = new Map();

for (const file of readdirSync(dir).filter((name) => name.endsWith('.json'))) {
    const name = file.replace(/-\d+\.json$/, '');
    const data = JSON.parse(readFileSync(join(dir, file), 'utf8'));
    const entry = {
        performance: data.categories.performance.score * 100,
        accessibility: data.categories.accessibility.score * 100,
        seo: data.categories.seo.score * 100,
        bestPractices: data.categories['best-practices'].score * 100,
        lcp: data.audits['largest-contentful-paint'].numericValue,
        cls: data.audits['cumulative-layout-shift'].numericValue,
        tbt: data.audits['total-blocking-time'].numericValue,
    };
    groups.set(name, [...(groups.get(name) ?? []), entry]);
}

const median = (values) => {
    const sorted = [...values].sort((a, b) => a - b);
    const middle = Math.floor(sorted.length / 2);
    return sorted.length % 2 ? sorted[middle] : (sorted[middle - 1] + sorted[middle]) / 2;
};
const spread = (values) => Math.max(...values) - Math.min(...values);
const round = (value, digits = 0) => Number(value).toFixed(digits);

console.log('## Lighthouse (mediana de 3 ejecuciones)\n');
console.log('| Ruta | n | Performance | A11y | SEO | Best practices | LCP | CLS | TBT | Dispersión LCP |');
console.log('|---|---|---|---|---|---|---|---|---|---|');

for (const [name, runs] of [...groups].sort(([a], [b]) => a.localeCompare(b))) {
    const lcpValues = runs.map((run) => run.lcp);
    console.log(
        `| ${name} | ${runs.length} | ${round(median(runs.map((run) => run.performance)))} | ${round(median(runs.map((run) => run.accessibility)))} | ${round(median(runs.map((run) => run.seo)))} | ${round(median(runs.map((run) => run.bestPractices)))} | ${round(median(lcpValues))} ms | ${round(median(runs.map((run) => run.cls)), 3)} | ${round(median(runs.map((run) => run.tbt)))} ms | ${round(spread(lcpValues))} ms |`,
    );
}

console.log(
    '\nObjetivos aspiracionales: Performance móvil ≥98, LCP ≤1.8 s (referencia 2.5 s), CLS ≤0.05, TBT ≤50 ms, accesibilidad 100 y SEO 100 en páginas indexables. `/precios` es `noindex` editorial: su SEO no se considera un fallo. Este workflow es informativo y no bloquea merges por variaciones de runners compartidos.',
);
