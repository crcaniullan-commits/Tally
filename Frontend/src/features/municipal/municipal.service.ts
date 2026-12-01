import { API } from '../../shared/api/rutas';
import { peticion } from '../../shared/api/cliente';
import { guardarLocal, leerLocal } from '../../shared/utils/almacen';

// Backoffice municipal (Historia 009): solo cuentas con rol municipal

export type ClaveAcceso = {
  id: string;
  code: string;
  redeemed_at: string | null;
  expires_at: string | null;
  revoked_at?: string | null;
  created_at: string;
};

export type ClaveEmitida = ClaveAcceso & { email: string; revocada?: boolean };

export type UsuarioMunicipal = {
  id: string;
  email: string;
  nombre: string;
  rut: { Cuerpo: number; DV: string };
  created_at: string;
  plan_expires_at: string | null;
};

// POST /v1/app/key/ → genera una clave de un solo uso y la envía al correo
export function emitirClave(email: string, token: string): Promise<ClaveAcceso> {
  return peticion<ClaveAcceso>(API.claves, { metodo: 'POST', cuerpo: { email: email.trim().toLowerCase() }, token });
}

// POST /v1/app/key/AccessID/{id} → reenvía el correo con la clave
export function reenviarClave(id: string, token: string): Promise<string> {
  return peticion<string>(API.reenviarClave(id), { metodo: 'POST', token });
}

// POST /v1/app/key/revoke/{code} → anula una clave que aún no se usa
export function revocarClave(code: string, token: string): Promise<string> {
  return peticion<string>(API.revocarClave(code), { metodo: 'POST', token });
}

// GET /v1/app/users/municipal/{rut} → busca un emprendedor por RUT (sin datos financieros)
export function buscarPorRut(rut: string, token: string): Promise<UsuarioMunicipal> {
  const limpio = rut.replace(/\./g, '').trim().toUpperCase();
  return peticion<UsuarioMunicipal>(API.usuarioPorRut(limpio), { token });
}

// El backend guarda las claves pero no el correo al que se enviaron:
// el correo se recuerda en el celular (por id de clave) y se une con el listado del backend.
const CLAVE_LOCAL = 'claves_emitidas';
const leerLocales = () => leerLocal<ClaveEmitida[]>(CLAVE_LOCAL, []);
export const guardarClavesEmitidas = (lista: ClaveEmitida[]) => guardarLocal(CLAVE_LOCAL, lista);

// GET /v1/aplicacion/claves/ → claves emitidas por este funcionario (de 100 en 100, las más nuevas primero)
async function listarClavesBackend(token: string): Promise<ClaveAcceso[]> {
  const todas: ClaveAcceso[] = [];
  for (let desplazamiento = 0; desplazamiento < 1000; desplazamiento += 100) {
    const pagina = (await peticion<ClaveAcceso[]>(`${API.claves}?limite=100&desplazamiento=${desplazamiento}`, { token })) ?? [];
    todas.push(...pagina);
    if (pagina.length < 100) break;
  }
  return todas;
}

// Listado completo: claves del backend + correo guardado en el celular.
// Si el backend no responde, se muestra lo guardado en el celular.
export async function listarClavesEmitidas(token: string | null): Promise<ClaveEmitida[]> {
  const locales = await leerLocales();
  if (!token) return locales;
  try {
    const remotas = await listarClavesBackend(token);
    const correoDe = new Map(locales.map((c) => [c.id, c.email]));
    return remotas.map((c) => ({ ...c, email: correoDe.get(c.id) ?? '—', revocada: !!c.revoked_at }));
  } catch {
    return locales;
  }
}
