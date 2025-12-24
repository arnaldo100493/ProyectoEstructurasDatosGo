package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tarea struct {
	nombre      string
	descripcion string
	completado  bool
}

type ListaTareas struct {
	tareas []Tarea
}

// Método para agregar tarea
func (l *ListaTareas) agregarTarea(t Tarea) {
	l.tareas = append(l.tareas, t)
}

// Método para marcar como completado
func (l *ListaTareas) marcarCompletado(indice int) {
	l.tareas[indice].completado = true
}

// Método para editar tarea
func (l *ListaTareas) editarTarea(indice int, t Tarea) {
	l.tareas[indice] = t
}

// Método para eliminar tarea
func (l *ListaTareas) eliminarTarea(indice int) {
	l.tareas = append(l.tareas[:indice], l.tareas[indice+1:]...)
}

func main() {
	//Instancia de lista de tareas
	lista := ListaTareas{}

	//Instancia de bufio para entrada de datos
	leer := bufio.NewReader(os.Stdin)
	for {
		var opcion int
		fmt.Println("Seleccione una opción:\n",
			"1. Agregar tarea\n",
			"2. Marcar tarea como completada\n",
			"3. Editar tarea\n",
			"4. Eliminar tarea\n",
			"5. Salir")

		fmt.Print("Ingrese la opción: ")
		fmt.Scanln(&opcion)

		switch opcion {
		case 1:
			var t Tarea
			fmt.Println("Ingrese el nombre de la tarea: ")
			t.nombre, _ = leer.ReadString('\n')
			fmt.Println("Ingrese la descripción de la tarea: ")
			t.descripcion, _ = leer.ReadString('\n')
			lista.agregarTarea(t)
			fmt.Println("Tarea agregada correctamente.")

		case 2:
			var indice int
			fmt.Print("Ingrese el índice de la tarea que desea marcar como completada: ")
			fmt.Scanln(&indice)
			lista.marcarCompletado(indice)
			fmt.Println("Tarea marcada como completada correctamente.")

		case 3:
			var indice int
			var t Tarea
			fmt.Print("Ingrese el índice de la tarea que desea actualizar: ")
			fmt.Scanln(&indice)
			fmt.Println("Ingrese el nombre de la tarea: ")
			t.nombre, _ = leer.ReadString('\n')
			fmt.Println("Ingrese la descripción de la tarea: ")
			t.descripcion, _ = leer.ReadString('\n')
			lista.editarTarea(indice, t)
			fmt.Println("Tarea actualizada correctamente.")

		case 4:
			var indice int
			fmt.Print("Ingrese el índice de la tarea que desea eliminar: ")
			fmt.Scanln(&indice)
			lista.eliminarTarea(indice)
			fmt.Println("Tarea eliminada correctamente.")

		case 5:
			fmt.Println("Saliendo del programa...")
			return

		default:
			fmt.Println("Opción inválida.")

		}
	}

	//Listar todas las tareas
	fmt.Println("Lista de tareas:")
	fmt.Println("==========================================")
	for i, t := range lista.tareas {
		fmt.Printf("%d. %s - %s - Completado: %t\n", i, t.nombre, t.descripcion, t.completado)
	}
	fmt.Println("==========================================")

}
