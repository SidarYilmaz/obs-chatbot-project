DROP TABLE IF EXISTS exam_results, grades, tuition_fees, students, advisors, courses, academic_calendar;

CREATE TABLE advisors (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL
);

CREATE TABLE students (
    id INT AUTO_INCREMENT PRIMARY KEY,
    student_number VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    department VARCHAR(100),
    advisor_id INT,
    FOREIGN KEY (advisor_id) REFERENCES advisors(id)
);


CREATE TABLE courses ( id INT AUTO_INCREMENT PRIMARY KEY, course_code VARCHAR(20) UNIQUE NOT NULL, course_name VARCHAR(255) NOT NULL, credit INT );
CREATE TABLE tuition_fees ( id INT AUTO_INCREMENT PRIMARY KEY, student_id INT NOT NULL, amount NUMERIC(10, 2) NOT NULL, due_date DATE NOT NULL, term VARCHAR(50) NOT NULL, paid BOOLEAN DEFAULT FALSE, FOREIGN KEY (student_id) REFERENCES students(id) );
CREATE TABLE grades ( id INT AUTO_INCREMENT PRIMARY KEY, student_id INT NOT NULL, course_id INT NOT NULL, term VARCHAR(50) NOT NULL, final_grade VARCHAR(5) NOT NULL, FOREIGN KEY (student_id) REFERENCES students(id), FOREIGN KEY (course_id) REFERENCES courses(id) );
CREATE TABLE exam_results ( id INT AUTO_INCREMENT PRIMARY KEY, student_id INT NOT NULL, course_id INT NOT NULL, exam_type VARCHAR(50) NOT NULL, grade INT, term VARCHAR(50) NOT NULL, FOREIGN KEY (student_id) REFERENCES students(id), FOREIGN KEY (course_id) REFERENCES courses(id) );
CREATE TABLE academic_calendar ( id INT AUTO_INCREMENT PRIMARY KEY, event VARCHAR(255) NOT NULL, start_date DATE, end_date DATE, term VARCHAR(50) NOT NULL );


INSERT INTO advisors (title, first_name, last_name) VALUES 
('Prof. Dr.', 'Ayse', 'Yilmaz'), 
('Doc. Dr.', 'Mehmet', 'Kaya'),
('Dr. Ogr. Uyesi', 'Fatma', 'Sahin'),
('Aras. Gor.', 'Can', 'Ozturk');


INSERT INTO students (student_number, password_hash, first_name, last_name, email, department, advisor_id) VALUES
('191213050', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Ali', 'Veli', 'ali.veli@ogr.edu.tr', 'Bilgisayar Muhendisligi', 1),
('201112040', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Zeynep', 'Celik', 'zeynep.celik@ogr.edu.tr', 'Makine Muhendisligi', 2),
('211213060', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Ahmet', 'Demir', 'ahmet.demir@ogr.edu.tr', 'Elektrik Muhendisligi', 3),
('221112070', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Elif', 'Koc', 'elif.koc@ogr.edu.tr', 'Endustri Muhendisligi', 4);


INSERT INTO courses (course_code, course_name, credit) VALUES 
('BLM3021', 'Veritabani Yonetim Sistemleri', 6), 
('MAT1001', 'Matematik I', 5),
('FIZ1001', 'Fizik I', 6),
('BLM2021', 'Nesne Yonelimli Programlama', 5),
('END2010', 'Yoneylem Arastirmasi', 6);

INSERT INTO tuition_fees (student_id, amount, due_date, term, paid) VALUES 
(1, 1400.50, '2025-09-15', '2025-2026 Guz', FALSE), 
(2, 0.00, '2025-09-15', '2025-2026 Guz', TRUE),
(3, 1850.00, '2026-02-10', '2025-2026 Bahar', FALSE),
(4, 1850.00, '2026-02-10', '2025-2026 Bahar', TRUE);

INSERT INTO grades (student_id, course_id, term, final_grade) VALUES 
(1, 1, '2024-2025 Bahar', 'BA'), 
(1, 2, '2023-2024 Guz', 'CC'),
(2, 2, '2023-2024 Guz', 'AA'),
(3, 3, '2024-2025 Guz', 'BB'),
(4, 5, '2024-2025 Guz', 'CB');

INSERT INTO exam_results (student_id, course_id, exam_type, grade, term) VALUES 
(1, 1, 'Vize', 80, '2024-2025 Bahar'), 
(1, 1, 'Final', 90, '2024-2025 Bahar'),
(1, 2, 'Vize', 60, '2023-2024 Guz'), 
(1, 2, 'Final', 75, '2023-2024 Guz'),
(3, 3, 'Vize', 85, '2024-2025 Guz'),
(3, 3, 'Final', 88, '2024-2025 Guz'),
(4, 5, 'Vize', 70, '2024-2025 Guz'),
(4, 5, 'Final', 72, '2024-2025 Guz');

INSERT INTO academic_calendar (event, start_date, end_date, term) VALUES 
('Guz Donemi Ders Kayitlari', '2025-08-19', '2025-08-23', '2025-2026 Guz'), 
('Guz Donemi Derslerin Baslangici', '2025-09-08', NULL, '2025-2026 Guz'), 
('Guz Donemi Vize Haftasi', '2025-11-03', '2025-11-09', '2025-2026 Guz'),
('Bahar Donemi Ders Kayitlari', '2026-01-26', '2026-01-30', '2025-2026 Bahar'),
('Bahar Donemi Derslerin Baslangici', '2026-02-09', NULL, '2025-2026 Bahar');
