# Assignment 1 - Go Basics

Проект содержит четыре упражнения по Go: библиотеку, геометрические фигуры, сотрудников компании и банковский счёт.

## Запуск

Из папки `assignment1` выполните:

```bash
go run .
```

Для проверки:

```bash
go vet ./...
```

## Главное меню

```text
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

## Примеры сессий

### Library

```text
1. Library
1. Add book
ID: B1
Title: Go Basics
Author: Student
Book added.
4. List available
B1: Go Basics by Student
0. Back
```

### Shapes

```text
2. Shapes
Rectangle  area: 12.00  perimeter: 14.00
Circle     area:  3.14  perimeter:  6.28
Square     area:  4.00  perimeter:  8.00
Triangle   area:  6.00  perimeter: 12.00
```

### Company

```text
3. Company
Full-time employee 1: Alice, monthly salary: 3000.00
Part-time employee 2: Bob, hourly rate: 20.00, hours worked: 80.00
```

### Bank

```text
4. Bank
1. Deposit
Amount: 100
Deposit successful.
3. Balance
Balance: 100.00
```
