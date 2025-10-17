-- ==========================================
-- CREACIÓN DE TABLAS BASE
-- ==========================================

CREATE TABLE Estudiante (
    student_id UUID PRIMARY KEY,
    student_codigo UNIQUEIDENTIFIER UNIQUE,
    nombres VARCHAR(100) NOT NULL,
    apellidos VARCHAR(100) NOT NULL,
    año_nacimiento DATE,
    correo_electronico VARCHAR(120) UNIQUE
);

CREATE TABLE Profesor (
    teacher_id UUID PRIMARY KEY,
    teacher_codigo UNIQUEIDENTIFIER UNIQUE,
    nombres VARCHAR(100) NOT NULL,
    apellidos VARCHAR(100) NOT NULL,
    año_nacimiento DATE,
    correo_electronico VARCHAR(120) UNIQUE
);

CREATE TABLE Coordinador (
    coordinador_id UUID PRIMARY KEY,
    nombres VARCHAR(100) NOT NULL,
    correo_electronico VARCHAR(120) UNIQUE,
    teacher_codigo UNIQUEIDENTIFIER,
    CONSTRAINT fk_coordinador_profesor FOREIGN KEY (teacher_codigo)
        REFERENCES Profesor(teacher_codigo)
);

CREATE TABLE Curso (
    course_id UUID PRIMARY KEY,
    course NUMERIC(6) NOT NULL,
    level NUMERIC(2),
    teacher_id UUID,
    CONSTRAINT fk_curso_profesor FOREIGN KEY (teacher_id)
        REFERENCES Profesor(teacher_id)
);

CREATE TABLE Asignatura (
    subject_id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    subject_codigo UNIQUEIDENTIFIER UNIQUE,
    teacher_id UUID,
    course_id UUID,
    CONSTRAINT fk_asignatura_profesor FOREIGN KEY (teacher_id)
        REFERENCES Profesor(teacher_id),
    CONSTRAINT fk_asignatura_curso FOREIGN KEY (course_id)
        REFERENCES Curso(course_id)
);

CREATE TABLE Notas (
    notas_id UUID PRIMARY KEY,
    subject_id UUID NOT NULL,
    student_id UUID NOT NULL,
    teacher_id UUID NOT NULL,
    coordinador_id UUID,
    nota NUMERIC(3,1),
    CONSTRAINT fk_notas_asignatura FOREIGN KEY (subject_id)
        REFERENCES Asignatura(subject_id),
    CONSTRAINT fk_notas_estudiante FOREIGN KEY (student_id)
        REFERENCES Estudiante(student_id),
    CONSTRAINT fk_notas_profesor FOREIGN KEY (teacher_id)
        REFERENCES Profesor(teacher_id),
    CONSTRAINT fk_notas_coordinador FOREIGN KEY (coordinador_id)
        REFERENCES Coordinador(coordinador_id)
);

CREATE TABLE Salon (
    salon_id UUID PRIMARY KEY,
    numero NUMERIC NOT NULL,
    piso NUMERIC,
    bloque NUMERIC,
    course_id UUID,
    CONSTRAINT fk_salon_curso FOREIGN KEY (course_id)
        REFERENCES Curso(course_id)
);

-- ==========================================
-- TABLA INTERMEDIA (N:M)
-- ==========================================

CREATE TABLE EstudianteCurso (
    student_id UUID NOT NULL,
    course_id UUID NOT NULL,
    PRIMARY KEY (student_id, course_id),
    CONSTRAINT fk_estudiantecurso_estudiante FOREIGN KEY (student_id)
        REFERENCES Estudiante(student_id)
        ON DELETE CASCADE,
    CONSTRAINT fk_estudiantecurso_curso FOREIGN KEY (course_id)
        REFERENCES Curso(course_id)
        ON DELETE CASCADE
);
