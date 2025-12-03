create table students(
    id serial primary key,
    name varchar,
    cpf varchar,
);

INSERT INTO students(name, cpf) VALUES
('joao', '123.456.789-09'),
('carla', '123.456.789-09'),
('joaquim', '123.456.789-09'),
('maria', '123.456.789-09');