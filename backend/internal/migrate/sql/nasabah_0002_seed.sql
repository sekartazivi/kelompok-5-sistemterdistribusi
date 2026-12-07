-- Data contoh nasabah bank syariah.
INSERT INTO nasabah (nama, nik, email, no_hp, alamat, tanggal_lahir, status) VALUES
('Ahmad Fauzi',            '3273010101900001', 'ahmad.fauzi@example.com',    '081234567801', 'Jl. Merdeka No. 10, Bandung',    '1990-01-01', 'aktif'),
('Siti Aminah',           '3273010201920002', 'siti.aminah@example.com',    '081234567802', 'Jl. Asia Afrika No. 5, Bandung', '1992-02-02', 'aktif'),
('Muhammad Rizky Pratama','3273010301950003', 'rizky.pratama@example.com',  '081234567803', 'Jl. Dago No. 21, Bandung',       '1995-03-03', 'aktif'),
('Dewi Lestari',          '3273010401880004', 'dewi.lestari@example.com',   '081234567804', 'Jl. Sukajadi No. 8, Bandung',    '1988-04-04', 'nonaktif'),
('Abdullah Hakim',        '3273010501810005', 'abdullah.hakim@example.com', '081234567805', 'Jl. Cihampelas No. 44, Bandung', '1981-05-05', 'aktif'),
('Nur Aisyah',            '3273010601990006', 'nur.aisyah@example.com',     '081234567806', 'Jl. Pasteur No. 12, Bandung',    '1999-06-06', 'aktif')
ON CONFLICT (nik) DO NOTHING;
