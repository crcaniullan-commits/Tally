import { API } from '../../shared/api/rutas';
import { peticion } from '../../shared/api/cliente';
import { aTipoApi, Categoria, CategoriaApi, categoriasPredeterminadas, PREFIJO_LOCAL, TipoMovimiento } from './categorias';

const ruta = (empresaId: string) => API.categorias(empresaId);

// GET → categorías globales + las propias de la empresa
export async function listarCategorias(empresaId: string, token: string): Promise<CategoriaApi[]> {
  return (await peticion<CategoriaApi[]>(ruta(empresaId), { token })) ?? [];
}

// POST → crea una categoría propia de la empresa, de ingresos o de egresos ("gasto" en el backend)
export function crearCategoria(nombre: string, tipo: TipoMovimiento, empresaId: string, token: string): Promise<CategoriaApi> {
  return peticion<CategoriaApi>(ruta(empresaId), { metodo: 'POST', cuerpo: { nombre: nombre.trim(), tipo: aTipoApi(tipo) }, token });
}

// Devuelve el id real de una categoría. Las predeterminadas ya existen en el backend como globales;
// solo si el backend no la tuviera (versión antigua) se crea en ese momento.
export async function obtenerIdReal(categoria: Categoria, empresaId: string, token: string): Promise<string> {
  if (!categoria.id.startsWith(PREFIJO_LOCAL)) return categoria.id;
  // Se crea con su nombre original (el nombre visible puede estar cambiado solo en el celular)
  const original = categoriasPredeterminadas.find((p) => p.clave === categoria.clave)?.nombre ?? categoria.nombre;
  const tipo = categoria.tipo === 'egreso' ? 'egreso' : 'ingreso';
  const creada = await crearCategoria(original, tipo, empresaId, token);
  return creada.id;
}

// PATCH → cambia el nombre de una categoría propia
export function renombrarCategoria(id: string, nombre: string, empresaId: string, token: string): Promise<unknown> {
  return peticion(API.categoria(empresaId, id), { metodo: 'PATCH', cuerpo: { nombre: nombre.trim() }, token });
}

// DELETE → elimina una categoría propia
export function eliminarCategoria(id: string, empresaId: string, token: string): Promise<unknown> {
  return peticion(API.categoria(empresaId, id), { metodo: 'DELETE', token });
}
