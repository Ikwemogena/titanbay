TRUNCATE TABLE transactions, investments, investors, funds RESTART IDENTITY CASCADE;

INSERT INTO funds (id, name, vintage_year, target_size_usd, status) VALUES
('550e8400-e29b-41d4-a716-446655440000', 'Titanbay Growth Fund I', 2024, 250000000.00, 'Fundraising'),
('660e8400-e29b-41d4-a716-446655440001', 'Titanbay Opportunities Fund II', 2025, 500000000.00, 'Investing'),
('770e8400-e29b-41d4-a716-446655440002', 'Titanbay Private Credit Fund III', 2026, 350000000.00, 'Fundraising');

INSERT INTO investors (id, name, investor_type, email) VALUES
('880e8400-e29b-41d4-a716-446655440003', 'Goldman Sachs Asset Management', 'Institution', 'investments@gsam.com'),
('990e8400-e29b-41d4-a716-446655440004', 'CalPERS', 'Institution', 'privateequity@calpers.gov.uk'),
('aa0e8400-e29b-41d4-a716-446655440005', 'Smith Family Office', 'Family Office', 'ops@smithfo.com'),
('bb0e8400-e29b-41d4-a716-446655440006', 'Northbridge Capital', 'Institution', 'team@northbridgecapital.com'),
('cc0e8400-e29b-41d4-a716-446655440007', 'Patel Family Office', 'Family Office', 'contact@patelfo.com');

INSERT INTO investments (id, investor_id, fund_id, amount_usd, investment_date) VALUES
('dd0e8400-e29b-41d4-a716-446655440008', '880e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440000', 50000000.00, '2026-02-15'),
('ee0e8400-e29b-41d4-a716-446655440009', '990e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440000', 75000000.00, '2026-03-22'),
('ff0e8400-e29b-41d4-a716-446655440010', 'aa0e8400-e29b-41d4-a716-446655440005', '660e8400-e29b-41d4-a716-446655440001', 150000000.00, '2026-01-18'),
('110e8400-e29b-41d4-a716-446655440011', 'bb0e8400-e29b-41d4-a716-446655440006', '660e8400-e29b-41d4-a716-446655440001', 60000000.00, '2026-04-12'),
('220e8400-e29b-41d4-a716-446655440012', 'cc0e8400-e29b-41d4-a716-446655440007', '770e8400-e29b-41d4-a716-446655440002', 45000000.00, '2026-05-03'),
('330e8400-e29b-41d4-a716-446655440013', '880e8400-e29b-41d4-a716-446655440003', '770e8400-e29b-41d4-a716-446655440002', 25000000.00, '2026-06-20');

INSERT INTO transactions (transaction_id, fund_id, amount, fee_percentage, calculated_fees, status, created_at) VALUES
('440e8400-e29b-41d4-a716-446655440014', '550e8400-e29b-41d4-a716-446655440000', 1000000.00, 2.5000, 25000.00, 'completed', '2026-01-20T08:30:00Z'),
('550e8400-e29b-41d4-a716-446655440015', '550e8400-e29b-41d4-a716-446655440000', 1500000.00, 2.5000, 37500.00, 'pending', '2026-02-11T16:45:00Z'),
('660e8400-e29b-41d4-a716-446655440016', '660e8400-e29b-41d4-a716-446655440001', 2500000.00, 3.0000, 75000.00, 'completed', '2026-03-15T11:00:00Z'),
('770e8400-e29b-41d4-a716-446655440017', '660e8400-e29b-41d4-a716-446655440001', 1250000.00, 3.0000, 37500.00, 'pending', '2026-04-20T09:10:00Z'),
('880e8400-e29b-41d4-a716-446655440018', '770e8400-e29b-41d4-a716-446655440002', 1750000.00, 2.7500, 48125.00, 'completed', '2026-05-22T14:00:00Z'),
('990e8400-e29b-41d4-a716-446655440019', '770e8400-e29b-41d4-a716-446655440002', 500000.00, 2.7500, 13750.00, 'pending', '2026-06-18T10:15:00Z');
