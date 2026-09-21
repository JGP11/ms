// Package cache envuelve a los repositorios de datos con una caché en memoria
// con tiempo de vida por entrada. Vive en la capa de infraestructura y no
// contiene reglas de negocio.
package cache

import (
	"sync"
	"time"
)

// Cache es una caché en memoria segura para uso concurrente.
type Cache struct {
	mu       sync.Mutex
	entradas map[string]entrada
	enVuelo  map[string]*vuelo
}

type entrada struct {
	valor  any
	expira time.Time
}

// vuelo representa un cálculo en curso, para que las llamadas que coincidan
// esperen al mismo resultado en lugar de repetir el trabajo.
type vuelo struct {
	hecho chan struct{}
	valor any
	err   error
}

// Nueva crea una caché vacía.
func Nueva() *Cache {
	return &Cache{
		entradas: map[string]entrada{},
		enVuelo:  map[string]*vuelo{},
	}
}

func (c *Cache) obtener(clave string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.entradas[clave]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expira) {
		delete(c.entradas, clave)
		return nil, false
	}
	return e.valor, true
}

func (c *Cache) guardar(clave string, valor any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entradas[clave] = entrada{valor: valor, expira: time.Now().Add(ttl)}
}

// recordar devuelve el valor cacheado de una clave o lo calcula y lo guarda.
// Si varias llamadas coinciden con el mismo cálculo, solo se ejecuta una: las
// demás esperan al mismo resultado (vuelo único).
func recordar[T any](c *Cache, clave string, ttl time.Duration, calcular func() (T, error)) (T, error) {
	if valor, ok := c.obtener(clave); ok {
		if tipado, ok := valor.(T); ok {
			return tipado, nil
		}
	}

	c.mu.Lock()
	if enCurso, ok := c.enVuelo[clave]; ok {
		c.mu.Unlock()
		<-enCurso.hecho
		return resultadoDelVuelo[T](enCurso)
	}
	enCurso := &vuelo{hecho: make(chan struct{})}
	c.enVuelo[clave] = enCurso
	c.mu.Unlock()

	valor, err := calcular()

	c.mu.Lock()
	enCurso.valor, enCurso.err = valor, err
	delete(c.enVuelo, clave)
	close(enCurso.hecho)
	c.mu.Unlock()

	if err != nil {
		var cero T
		return cero, err
	}
	c.guardar(clave, valor, ttl)
	return valor, nil
}

func resultadoDelVuelo[T any](v *vuelo) (T, error) {
	if v.err != nil {
		var cero T
		return cero, v.err
	}
	if tipado, ok := v.valor.(T); ok {
		return tipado, nil
	}
	var cero T
	return cero, nil
}
