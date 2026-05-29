-- VoltPM Sample Data — Electric Utility Capital Projects
-- Represents a realistic NS Power / electric utility capital portfolio

BEGIN;

-- ──────────────────────────────────────────────
-- Portfolio
-- ──────────────────────────────────────────────
INSERT INTO portfolios (name, description, status) VALUES
  ('NS Power Capital Portfolio 2025-2030',
   'Five-year capital investment program for grid modernization, generation, and infrastructure',
   'active');

-- ──────────────────────────────────────────────
-- Programs
-- ──────────────────────────────────────────────
INSERT INTO programs (portfolio_id, name, status, budget_total, budget_spent) VALUES
  (1, 'Grid Modernization',         'active',  185000000, 42300000),
  (1, 'Generation & Renewables',    'active',  220000000, 67800000),
  (1, 'Transmission Infrastructure','active',  155000000, 28900000),
  (1, 'Distribution Reliability',   'active',   98000000, 31200000),
  (1, 'Customer & Digital',         'active',   42000000, 11500000);

-- ──────────────────────────────────────────────
-- Projects
-- ──────────────────────────────────────────────
INSERT INTO projects
  (program_id, name, status, phase, priority,
   budget_planned, budget_actual, budget_forecast,
   schedule_variance, cost_variance,
   start_date, end_date)
VALUES
  -- Grid Modernization (program 1)
  (1, 'Advanced Metering Infrastructure Rollout',  'active',    'execution',    1,  45000000,  18200000,  46500000,  12,  1500000, '2024-01-15', '2026-06-30'),
  (1, 'SCADA System Upgrade — Eastern Region',     'active',    'execution',    2,  28000000,   9800000,  27500000,  -5,  -500000, '2024-03-01', '2025-12-31'),
  (1, 'Substation Automation Phase 2',             'active',    'design',       2,  32000000,   4200000,  33000000,   0,  1000000, '2024-06-01', '2026-03-31'),
  (1, 'Distributed Energy Resource Mgmt System',  'planning',  'initiation',   3,  22000000,    450000,  22000000,   0,        0, '2025-01-01', '2027-06-30'),
  (1, 'Grid Edge Sensor Network',                 'planning',  'planning',     3,  18000000,    180000,  18000000,   0,        0, '2025-04-01', '2027-12-31'),

  -- Generation & Renewables (program 2)
  (2, 'Offshore Wind Development — Phase 1',      'active',    'execution',    1,  95000000,  38700000, 102000000,  21,  7000000, '2023-09-01', '2027-12-31'),
  (2, 'Battery Energy Storage System — Truro',    'active',    'execution',    1,  34000000,  12100000,  35500000,   8,  1500000, '2024-02-01', '2025-11-30'),
  (2, 'Solar Farm — Cape Breton 50MW',            'active',    'construction', 2,  52000000,  28900000,  54000000,  14,  2000000, '2023-12-01', '2025-09-30'),
  (2, 'Pumped Hydro Feasibility Study',           'completed', 'closure',      3,   3500000,   3480000,   3500000,   2,   -20000, '2023-06-01', '2024-12-31'),
  (2, 'Hydrogen Pilot Program',                   'planning',  'initiation',   4,  12000000,    120000,  12000000,   0,        0, '2025-07-01', '2028-06-30'),

  -- Transmission Infrastructure (program 3)
  (3, 'Cape Breton Transmission Reinforcement',   'active',    'execution',    1,  68000000,  15600000,  71000000,  18,  3000000, '2024-01-01', '2027-06-30'),
  (3, '345kV Line Rebuild — Onslow to Truro',     'active',    'design',       1,  42000000,   7300000,  42000000,   0,        0, '2024-06-01', '2026-12-31'),
  (3, 'Transformer Replacement Program',          'active',    'execution',    2,  28000000,   5800000,  28500000,   3,   500000, '2024-03-01', '2026-03-31'),
  (3, 'Underground Cable Conversion — HRM',       'on_hold',   'planning',     3,  17000000,   1200000,  17000000,  30,        0, '2024-09-01', '2027-03-31'),

  -- Distribution Reliability (program 4)
  (4, 'Pole Replacement Program 2025-2027',       'active',    'execution',    2,  38000000,  14200000,  39000000,   5,  1000000, '2024-01-01', '2027-12-31'),
  (4, 'Underground Fault Location System',        'active',    'design',       2,  12000000,   2100000,  12200000,   2,   200000, '2024-04-01', '2025-12-31'),
  (4, 'Vegetation Management Automation',         'active',    'execution',    3,  18000000,   6300000,  17500000,  -7,  -500000, '2023-10-01', '2025-09-30'),
  (4, 'Storm Hardening — Coastal Zone',           'planning',  'planning',     2,  30000000,    300000,  30000000,   0,        0, '2025-03-01', '2027-12-31'),

  -- Customer & Digital (program 5)
  (5, 'Customer Portal Modernization',            'active',    'execution',    2,  14000000,   5800000,  14500000,   6,   500000, '2024-02-01', '2025-09-30'),
  (5, 'Outage Management System Upgrade',         'active',    'testing',      1,  16000000,   8900000,  16800000,  10,   800000, '2023-11-01', '2025-06-30'),
  (5, 'Mobile Workforce Management',              'completed', 'closure',      3,   8500000,   8350000,   8500000,  -3,  -150000, '2023-01-01', '2024-12-31'),
  (5, 'GIS Modernization',                        'planning',  'initiation',   3,   5000000,    150000,   5000000,   0,        0, '2025-06-01', '2026-12-31');

-- ──────────────────────────────────────────────
-- Project Health
-- ──────────────────────────────────────────────
INSERT INTO project_health (project_id, schedule_rag, budget_rag, scope_rag, overall_rag) VALUES
  -- AMI Rollout: schedule amber (12d late), budget amber
  (1, 'amber', 'amber', 'green', 'amber'),
  -- SCADA Upgrade: ahead of schedule = green
  (2, 'green', 'green', 'green', 'green'),
  -- Substation Automation: on track
  (3, 'green', 'amber', 'green', 'green'),
  -- DERMS: planning, green
  (4, 'green', 'green', 'green', 'green'),
  -- Grid Edge: planning
  (5, 'green', 'green', 'green', 'green'),
  -- Offshore Wind: red (21d late, over budget)
  (6, 'red', 'red', 'amber', 'red'),
  -- BESS Truro: amber
  (7, 'amber', 'amber', 'green', 'amber'),
  -- Solar Farm: amber
  (8, 'amber', 'amber', 'green', 'amber'),
  -- Pumped Hydro: completed green
  (9, 'green', 'green', 'green', 'green'),
  -- Hydrogen Pilot: planning
  (10, 'green', 'green', 'green', 'green'),
  -- CB Transmission: amber (18d late)
  (11, 'amber', 'amber', 'green', 'amber'),
  -- 345kV Line: green
  (12, 'green', 'green', 'green', 'green'),
  -- Transformer: green
  (13, 'green', 'green', 'green', 'green'),
  -- Underground HRM: red (on hold, 30d late)
  (14, 'red', 'green', 'amber', 'red'),
  -- Pole Replacement: amber
  (15, 'amber', 'amber', 'green', 'amber'),
  -- Underground Fault: green
  (16, 'green', 'green', 'green', 'green'),
  -- Vegetation Mgmt: green (ahead)
  (17, 'green', 'green', 'green', 'green'),
  -- Storm Hardening: planning
  (18, 'green', 'green', 'green', 'green'),
  -- Customer Portal: amber
  (19, 'amber', 'amber', 'green', 'amber'),
  -- OMS Upgrade: amber (10d late)
  (20, 'amber', 'amber', 'green', 'amber'),
  -- Mobile Workforce: completed
  (21, 'green', 'green', 'green', 'green'),
  -- GIS: planning
  (22, 'green', 'green', 'green', 'green');

-- ──────────────────────────────────────────────
-- Milestones (key projects)
-- ──────────────────────────────────────────────
INSERT INTO milestones (project_id, name, planned_date, actual_date, status) VALUES
  -- AMI Rollout
  (1, 'Vendor contract signed',             '2024-02-28', '2024-02-25', 'green'),
  (1, 'Pilot deployment (5,000 meters)',    '2024-06-30', '2024-07-15', 'amber'),
  (1, 'Zone 1 deployment complete',         '2025-03-31', NULL,         'amber'),
  (1, 'Province-wide rollout complete',     '2026-06-30', NULL,         'green'),
  -- Offshore Wind
  (6, 'Environmental assessment approval',  '2024-04-30', '2024-06-10', 'amber'),
  (6, 'Turbine foundation installation',    '2025-09-30', NULL,         'red'),
  (6, 'First power generation',             '2027-03-31', NULL,         'amber'),
  (6, 'Commercial operation',               '2027-12-31', NULL,         'green'),
  -- Solar Farm
  (8, 'Site preparation complete',          '2024-03-31', '2024-04-05', 'amber'),
  (8, 'Panel installation 50%',             '2024-09-30', '2024-10-15', 'amber'),
  (8, 'Commissioning complete',             '2025-09-30', NULL,         'amber'),
  -- OMS Upgrade
  (20, 'Requirements sign-off',             '2024-01-31', '2024-01-28', 'green'),
  (20, 'UAT complete',                      '2025-03-31', NULL,         'amber'),
  (20, 'Go-live',                           '2025-06-30', NULL,         'amber');

-- ──────────────────────────────────────────────
-- Work Packages (sample for key projects)
-- ──────────────────────────────────────────────
INSERT INTO work_packages
  (project_id, subject, type, status, assignee_id, estimated_hours, spent_hours, percent_done, start_date, due_date)
VALUES
  -- AMI Rollout WPs
  (1, 'Network infrastructure deployment',   'feature',   'in_progress', 'jsmith@nsp.ca',    2400,  1850,  77, '2024-04-01', '2025-06-30'),
  (1, 'Meter procurement and staging',       'task',      'done',        'mbrown@nsp.ca',    1200,  1210, 100, '2024-02-01', '2024-08-31'),
  (1, 'Customer notification campaign',      'task',      'in_progress', 'klee@nsp.ca',       400,   280,  70, '2024-09-01', '2025-12-31'),
  (1, 'Integration with billing system',     'feature',   'in_progress', 'dchen@nsp.ca',     1800,  1100,  61, '2024-06-01', '2025-09-30'),
  (1, 'MDM platform configuration',          'feature',   'in_progress', 'awall@nsp.ca',     2200,  1650,  75, '2024-04-01', '2025-06-30'),
  (1, 'Field crew training',                 'task',      'new',         'training@nsp.ca',   600,     0,   0, '2025-01-01', '2025-09-30'),

  -- Offshore Wind WPs
  (6, 'Geotechnical survey',                 'task',      'done',        'rjones@nsp.ca',     800,   820, 100, '2023-10-01', '2024-03-31'),
  (6, 'Foundation engineering design',       'feature',   'in_progress', 'eng-team@nsp.ca',  3200,  2100,  66, '2024-01-01', '2025-06-30'),
  (6, 'Turbine procurement',                 'task',      'in_progress', 'procurement@nsp.ca',600,   380,  63, '2024-03-01', '2025-03-31'),
  (6, 'Electrical export cable',             'feature',   'new',         'ecable@nsp.ca',    4800,     0,   0, '2025-07-01', '2026-12-31'),
  (6, 'Grid connection design',              'feature',   'in_progress', 'grid-eng@nsp.ca',  2400,  1200,  50, '2024-06-01', '2025-09-30'),

  -- OMS Upgrade WPs
  (20, 'Legacy system data migration',       'feature',   'in_progress', 'dba@nsp.ca',       1600,   940,  59, '2024-06-01', '2025-04-30'),
  (20, 'Mobile crew app integration',        'feature',   'in_progress', 'mobile@nsp.ca',    1200,   820,  68, '2024-08-01', '2025-05-31'),
  (20, 'Call center interface',              'task',      'done',        'cc-team@nsp.ca',    800,   790, 100, '2024-03-01', '2024-09-30'),
  (20, 'Performance testing',               'task',      'in_progress', 'qa@nsp.ca',         400,   180,  45, '2025-01-01', '2025-04-30'),
  (20, 'User acceptance testing',           'task',      'new',         'uat@nsp.ca',         600,     0,   0, '2025-03-01', '2025-05-31');

COMMIT;

-- Verify
SELECT
  'portfolios' AS tbl, COUNT(*) FROM portfolios
UNION ALL SELECT 'programs',  COUNT(*) FROM programs
UNION ALL SELECT 'projects',  COUNT(*) FROM projects
UNION ALL SELECT 'project_health', COUNT(*) FROM project_health
UNION ALL SELECT 'milestones', COUNT(*) FROM milestones
UNION ALL SELECT 'work_packages', COUNT(*) FROM work_packages;
