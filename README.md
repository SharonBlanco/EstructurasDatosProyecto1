# Sistema de Gestión de Personal y Recursos

## Resumen Ejecutivo
Este repositorio contiene el código fuente de un sistema de gestión por consola (CLI) desarrollado íntegramente en Go. El propósito fundamental de este proyecto es evidenciar el dominio en el diseño, implementación y administración de estructuras de datos dinámicas en memoria desde cero, prescindiendo del uso de colecciones prefabricadas o bibliotecas externas de alto nivel.

El software simula el ecosistema organizacional de una empresa, facilitando el registro y la vinculación de Empleados, Jefaturas, Productos y Suministros. Esto se logra mediante la implementación de punteros y listas doblemente enlazadas para establecer relaciones complejas entre entidades.

## Competencias Técnicas y Arquitectura
El diseño del código fuente demuestra las siguientes capacidades de ingeniería de software:

* **Gestión de Memoria y Punteros:** Implementación manual de Listas Doblemente Enlazadas (`*Node`, `Prev`, `Next`) para asegurar una manipulación eficiente de la memoria y optimizar los tiempos de acceso y modificación.
* **Funciones de Orden Superior (Higher-Order Functions):** Inyección de lógica de ordenamiento dinámico mediante el paso de funciones como parámetros (por ejemplo, en el método `InsertInOrder`). Esto permite ordenar los registros por diferentes criterios (como Nombre o Edad) de manera limpia y escalable.
* **Tipado Dinámico e Interfaces:** Utilización de la interfaz vacía de Go (`any`) combinada con sentencias `switch type`. Esta técnica permite la construcción de nodos genéricos capaces de almacenar de forma segura y tipada cualquier entidad del sistema (Empleado, Jefe, Producto).
* **Diseño Modular:** Estructuración del proyecto con separación de responsabilidades a través de paquetes bien definidos (`Structs`, `Functions`, `main`), lo que garantiza un código mantenible y preparado para escalabilidad.

## Entorno Tecnológico
* **Lenguaje de Programación:** Go 1.20
* **Paradigma de Desarrollo:** Programación procedimental avanzada estructurada sobre tipos de datos definidos por el usuario.

## Funcionalidades Principales
El sistema garantiza operaciones estables sobre las estructuras de memoria a través de las siguientes funcionalidades:

1. **Inserción Dinámica y Ordenamiento Automático:** Registro de personal en tiempo de ejecución con un algoritmo de ordenamiento que ubica el nodo en la posición correcta de memoria de forma inmediata.
2. **Mapeo Relacional de Entidades:** Capacidad del sistema para enlazar dinámicamente el perfil de un empleado con el nodo específico en memoria que contiene los datos de su jefatura directa.
3. **Mantenimiento Estructural (CRUD):**
   * Búsqueda secuencial eficiente de registros.
   * Modificación segura de atributos internos de los nodos (salario, puesto, turno).
   * Eliminación de registros con recálculo automático de punteros para prevenir fugas de memoria y excepciones de referencias nulas.

## Autora

**Sharon Blanco** Estudiante en el Tecnológico de Costa Rica (TEC).
