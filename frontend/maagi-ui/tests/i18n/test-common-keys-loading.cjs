const fs = require('fs');
const path = require('path');

console.log('=== ENHANCED COMMON KEYS LOADING TEST ===\n');

// Load enhanced common files directly
const enCommon = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/enhanced/en/common.json'), 'utf8'));
const frCommon = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/enhanced/fr/common.json'), 'utf8'));

// Load main locale files to check if they already have these keys
const enMain = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/en.json'), 'utf8'));
const frMain = JSON.parse(fs.readFileSync(path.join(__dirname, 'src/locales/fr.json'), 'utf8'));

console.log('1. Enhanced Common Keys Check:');
const commonKeys = [
  'manage', 'edit', 'delete', 'clearFilters', 'apply'
];

commonKeys.forEach(key => {
  const enKey = enCommon.general?.[key];
  const frKey = frCommon.general?.[key];
  console.log(`   - common.general.${key}:`);
  console.log(`     EN: ${enKey ? '✅' : '❌'} "${enKey || 'MISSING'}"`);
  console.log(`     FR: ${frKey ? '✅' : '❌'} "${frKey || 'MISSING'}"`);
});

console.log('\n2. Filter Keys Check:');
const filterKeys = ['clear', 'apply'];

filterKeys.forEach(key => {
  const enKey = enCommon.filters?.[key];
  const frKey = frCommon.filters?.[key];
  console.log(`   - common.filters.${key}:`);
  console.log(`     EN: ${enKey ? '✅' : '❌'} "${enKey || 'MISSING'}"`);
  console.log(`     FR: ${frKey ? '✅' : '❌'} "${frKey || 'MISSING'}"`);
});

console.log('\n3. Main Locale Files Check (should be empty of these keys):');
console.log(`   - Main en.json has common.general.manage: ${enMain.common?.general?.manage ? '❌ DUPLICATE' : '✅ CLEAN'}`);
console.log(`   - Main fr.json has common.general.manage: ${frMain.common?.general?.manage ? '❌ DUPLICATE' : '✅ CLEAN'}`);

console.log('\n4. Enhanced Common File Structure:');
console.log('   EN enhanced common sections:', Object.keys(enCommon));
console.log('   FR enhanced common sections:', Object.keys(frCommon));

// Test if the merge function would work correctly
function testMerge() {
  const testBase = { 
    common: { 
      existing: 'base value',
      oldKey: 'should remain'
    }
  };
  
  const testEnhanced = {
    common: {
      general: {
        manage: 'Manage',
        edit: 'Edit'
      },
      filters: {
        clear: 'Clear',
        apply: 'Apply'
      }
    }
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
  
  console.log('\n5. Merge Function Test:');
  console.log('   Merged structure keys:', Object.keys(merged.common));
  console.log('   Has general section:', !!merged.common.general);
  console.log('   Has filters section:', !!merged.common.filters);
  console.log('   Preserved existing key:', merged.common.existing);
  console.log('   Enhanced manage key:', merged.common.general?.manage);
}

testMerge();

console.log('\n6. Expected Translation Key Paths:');
console.log('   Components should use: $t("common.general.manage")');
console.log('   Components should use: $t("common.general.edit")');
console.log('   Components should use: $t("common.filters.clear")');
console.log('   Components should use: $t("common.filters.apply")');

console.log('\n✅ DIAGNOSTIC COMPLETE');
console.log('If enhanced i18n is working correctly, these keys should be available in components.');