-- +goose Up
-- Migration: Seed Côte d'Ivoire banks into financial.bank_catalog
-- Purpose: Provide reference data for cheque payment capture — Ivoirian bank list
-- Date: 2026-04-18

INSERT INTO financial.bank_catalog (country, short_name, full_name, swift_code) VALUES
    ('CI', 'BNI',    'Banque Nationale d''Investissement',                                              'ABORCIAB'),
    ('CI', 'SIB',    'Société Ivoirienne de Banque',                                                    'SIBICIAB'),
    ('CI', 'SGBCI',  'Société Générale Côte d''Ivoire',                                                 'SGABCIAB'),
    ('CI', 'BICICI', 'Banque Internationale pour le Commerce et l''Industrie de Côte d''Ivoire',        'BICICIAS'),
    ('CI', 'Ecobank','Ecobank Côte d''Ivoire',                                                          'EABORCIA'),
    ('CI', 'Orabank','Orabank Côte d''Ivoire',                                                          'OABORCIA'),
    ('CI', 'BOA',    'Bank of Africa Côte d''Ivoire',                                                   'AFRICIAS'),
    ('CI', 'NSIA',   'NSIA Banque',                                                                     'NSIACIAB'),
    ('CI', 'Coris',  'Coris Bank International Côte d''Ivoire',                                         NULL),
    ('CI', 'Bridge', 'Bridge Bank Group',                                                               NULL),
    ('CI', 'UBA',    'United Bank for Africa Côte d''Ivoire',                                           'UNABCIAS'),
    ('CI', 'Versus', 'Versus Bank',                                                                     NULL),
    ('CI', 'BACI',   'Banque Atlantique Côte d''Ivoire',                                                'ATLACIAM'),
    ('CI', 'GTBank', 'Guaranty Trust Bank Côte d''Ivoire',                                              NULL),
    ('CI', 'Access', 'Access Bank Côte d''Ivoire',                                                      NULL),
    ('CI', 'BHCI',   'Banque de l''Habitat de Côte d''Ivoire',                                          'BHAOCIAB'),
    ('CI', 'BIAO',   'BIAO Côte d''Ivoire',                                                             'BIAOCIAB'),
    ('CI', 'SCB',    'Standard Chartered Bank CI',                                                      NULL)
ON CONFLICT (country, short_name) DO NOTHING;

-- +goose Down
DELETE FROM financial.bank_catalog
WHERE country = 'CI'
  AND short_name IN (
    'BNI', 'SIB', 'SGBCI', 'BICICI', 'Ecobank', 'Orabank', 'BOA', 'NSIA',
    'Coris', 'Bridge', 'UBA', 'Versus', 'BACI', 'GTBank', 'Access', 'BHCI',
    'BIAO', 'SCB'
  );
