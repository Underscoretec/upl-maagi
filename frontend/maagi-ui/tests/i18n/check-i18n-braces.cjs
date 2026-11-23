const fs = require('fs');
const path = require('path');

const i18nEnDir = path.resolve(__dirname, '../../src/locales/enhanced/en'); // adjust to your i18n folder
const i18nFrDir = path.resolve(__dirname, '../../src/locales/enhanced/fr'); // adjust to your i18n folder
const braceRegex = /{[^{}]*}/g;

function countBraces(str) {
  let open = 0, close = 0;
  for (const char of str) {
    if (char === '{') open++;
    if (char === '}') close++;
  }
  return { open, close };
}

function scanFile(filePath) {
  const content = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  const errors = [];

  function check(key, value) {
    if (typeof value === 'string') {
      const { open, close } = countBraces(value);
      if (open !== close) {
        errors.push({ key, value, open, close });
      }
    } else if (typeof value === 'object') {
      for (const subKey in value) {
        check(`${key}.${subKey}`, value[subKey]);
      }
    }
  }

  for (const key in content) {
    check(key, content[key]);
  }

  return errors;
}

fs.readdirSync(i18nEnDir).forEach(file => {
  if (file.endsWith('.json')) {
    const filePath = path.join(i18nEnDir, file);
    const issues = scanFile(filePath);
    if (issues.length) {
      console.log(`❌ Issues in ${file}:`);
      issues.forEach(({ key, value, open, close }) => {
        console.log(`  - ${key}: unmatched braces (open: ${open}, close: ${close})`);
        console.log(`    → ${value}`);
      });
    } else {
      console.log(`✅ ${file} is clean`);
    }
  }
});

