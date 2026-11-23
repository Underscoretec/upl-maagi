const fs = require('fs');
const path = require('path');

console.log('=== COMMON ROOT LEVEL KEYS TEST ===\n');

// Load enhanced common files
const enCommon = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/enhanced/en/common.json'), 'utf8'));
const frCommon = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/enhanced/fr/common.json'), 'utf8'));

console.log('1. Root Level Common Keys Check:');
const rootKeys = ['manage', 'edit', 'delete', 'clearFilters', 'apply', 'cancel', 'save'];

rootKeys.forEach(key => {
  const enKey = enCommon[key];
  const frKey = frCommon[key];
  console.log(`   - common.${key}:`);
  console.log(`     EN: ${enKey ? '✅' : '❌'} "${enKey || 'MISSING'}"`);
  console.log(`     FR: ${frKey ? '✅' : '❌'} "${frKey || 'MISSING'}"`);
});

// Test merge simulation
console.log('\n2. Merge Test Simulation:');
const testBase = {
  common: {
    existing: 'base value',
    currency: 'XOF'
  }
};

const testEnhanced = {
  common: enCommon
};

const deepMerge = (target, source) => {
  const result = { ...target };
  for (const key in source) {
    if (source.hasOwnProperty(key)) {
      if (source[key] && typeof source[key] === 'object' && !Array.isArray(source[key])) {
        if (result[key] && typeof result[key] === 'object' && !Array.isArray(result[key])) {
          result[key] = deepMerge(result[key], source[key]);
        } else {
          result[key] = source[key];
        }
      } else {
        result[key] = source[key];
      }
    }
  }
  return result;
};

const merged = deepMerge(testBase, testEnhanced);

console.log('   Merged common.manage:', merged.common.manage);
console.log('   Merged common.clearFilters:', merged.common.clearFilters);
console.log('   Preserved common.existing:', merged.common.existing);
console.log('   Preserved common.currency:', merged.common.currency);

console.log('\n3. Expected Usage in Components:');
console.log('   {{ $t("common.manage") }}     → Should resolve to "Manage"');
console.log('   {{ $t("common.edit") }}       → Should resolve to "Edit"');
console.log('   {{ $t("common.delete") }}     → Should resolve to "Delete"');
console.log('   {{ $t("common.clearFilters") }} → Should resolve to "Clear Filters"');
console.log('   {{ $t("common.apply") }}      → Should resolve to "Apply"');

const allKeysPresent = rootKeys.every(key => enCommon[key] && frCommon[key]);

console.log(`\n4. Summary:`);
console.log(`   All root-level keys present: ${allKeysPresent ? '✅ YES' : '❌ NO'}`);
console.log(`   Enhanced i18n should now resolve common keys correctly.`);

if (allKeysPresent) {
  console.log('\n🎉 SUCCESS: All common keys are now available at the expected paths!');
} else {
  console.log('\n⚠️ WARNING: Some keys are still missing.');
}