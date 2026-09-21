import { ChevronDownIcon } from '@heroicons/react/24/outline'
import { useState, type ReactNode } from 'react'
import { useDetallePartido } from '../api'
import type {
  DetallePartido,
  EnVivo,
  EquipoPartido,
  LineaEquipo,
  PartidoResumen,
  StatsPitcher,
} from '../types'
import { sinDato, textoEstado } from '../utils/fecha'
import { BadgeRacha } from './BadgeRacha'
import { BotonReintentar } from './BotonReintentar'
import { Diamante } from './Diamante'

interface Props {
  partido: PartidoResumen
  fecha: string
  temporada: number
}

export function TarjetaPartido({ partido, fecha, temporada }: Props) {
  const [abierta, setAbierta] = useState(false)
  const detalle = useDetallePartido(
    partido.id,
    fecha,
    temporada,
    abierta,
    partido.en_vivo?.pitcher_local_id ?? 0,
    partido.en_vivo?.pitcher_visitante_id ?? 0,
  )

  return (
    <article
      className="mx-auto w-full max-w-2xl overflow-hidden rounded-lg border border-border bg-surface"
      style={{ borderLeft: `4px solid ${partido.local.color}` }}
    >
      <button
        type="button"
        onClick={() => setAbierta((valor) => !valor)}
        aria-expanded={abierta}
        className="w-full text-left"
      >
        <Cabecera partido={partido} abierta={abierta} />
        <Marcador partido={partido} />
        {partido.en_vivo && <QuienBatea enVivo={partido.en_vivo} />}
      </button>

      {abierta && (
        <div className="border-t border-border px-4 py-4">
          {detalle.isPending && (
            <p className="text-sm text-text-secondary">Cargando estadísticas…</p>
          )}
          {detalle.isError && (
            <p className="text-sm text-text-secondary">
              No se pudieron cargar las estadísticas.
              <span className="mt-1 block text-text-disabled">
                {detalle.error instanceof Error ? detalle.error.message : 'Error desconocido'}
              </span>
              <BotonReintentar onClick={() => detalle.refetch()} />
            </p>
          )}
          {detalle.data && <ContenidoDetalle detalle={detalle.data} partido={partido} />}
        </div>
      )}
    </article>
  )
}

interface CabeceraProps {
  partido: PartidoResumen
  abierta: boolean
}

function Cabecera({ partido, abierta }: CabeceraProps) {
  const enVivo = partido.en_vivo
  return (
    <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-3 border-b border-border px-3 py-1.5">
      <span className="col-start-1 min-w-0 truncate text-xs text-text-secondary">
        {textoEstado(partido.estado, partido.inicio)}
      </span>
      {enVivo && (
        <span className="col-start-2 hidden items-center gap-2 sm:flex">
          <Diamante bases={enVivo.bases} color={colorAlBate(partido)} className="h-7 w-7" />
          <TextoEnVivo enVivo={enVivo} />
        </span>
      )}
      <ChevronDownIcon
        className={[
          'col-start-3 h-4 w-4 shrink-0 justify-self-end text-text-secondary transition-transform',
          abierta ? 'rotate-180' : '',
        ].join(' ')}
        aria-hidden="true"
      />
    </div>
  )
}

// El estado en vivo en una línea: inning y mitad, conteo y outs.
function TextoEnVivo({ enVivo }: { enVivo: EnVivo }) {
  const mitad = enVivo.alta ? 'alta' : 'baja'
  return (
    <span className="text-[11px] text-text-secondary sm:text-xs sm:whitespace-nowrap">
      {enVivo.inning}ª {mitad} · {enVivo.balls}-{enVivo.strikes} · {enVivo.outs} outs
    </span>
  )
}

// Color con el que se pinta el diamante: el del equipo que está al bate.
function colorAlBate(partido: PartidoResumen): string {
  return partido.en_vivo?.bate_local ? partido.local.color : partido.visitante.color
}

function Marcador({ partido }: { partido: PartidoResumen }) {
  const conCifras = partido.estado !== 'Programado'

  return (
    <>
      {/* Móvil: equipos y cifras, con el estado en vivo en su propia fila. */}
      <div className="px-3 py-1.5 sm:hidden">
        <EncabezadosCifras className="justify-end" />
        <div className="flex items-center justify-between gap-3">
          <FilaNombre equipo={partido.visitante} />
          <FilaCifras linea={partido.linea_visitante} conCifras={conCifras} />
        </div>
        <div className="flex items-center justify-between gap-3">
          <FilaNombre equipo={partido.local} />
          <FilaCifras linea={partido.linea_local} conCifras={conCifras} />
        </div>
        {partido.en_vivo && (
          <div className="mt-1.5 flex items-center gap-2 border-t border-border pt-1.5">
            <Diamante
              bases={partido.en_vivo.bases}
              color={colorAlBate(partido)}
              className="h-7 w-7"
            />
            <TextoEnVivo enVivo={partido.en_vivo} />
          </div>
        )}
      </div>

      {/* Escritorio: los equipos enfrentados con el marcador en el centro. */}
      <div className="hidden px-4 py-2 sm:block">
        <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-4">
          <EquipoEnfrentado equipo={partido.visitante} lado="izquierda" />
          <MarcadorCarreras partido={partido} conCifras={conCifras} />
          <EquipoEnfrentado equipo={partido.local} lado="derecha" />
        </div>
      </div>
    </>
  )
}

function EncabezadosCifras({ className = '' }: { className?: string }) {
  return (
    <div
      className={[
        'flex gap-2 text-[11px] uppercase tracking-wide text-text-disabled',
        className,
      ].join(' ')}
    >
      <span className="w-6 text-right">R</span>
      <span className="w-6 text-right">H</span>
      <span className="w-6 text-right">E</span>
    </div>
  )
}

function FilaNombre({ equipo }: { equipo: EquipoPartido }) {
  return (
    <span className="flex min-w-0 items-center gap-2">
      <img src={equipo.logo_url} alt="" className="h-5 w-5 shrink-0" loading="lazy" />
      <span className="truncate text-sm font-medium">{equipo.abreviatura}</span>
    </span>
  )
}

function FilaCifras({ linea, conCifras }: { linea: LineaEquipo; conCifras: boolean }) {
  const vacio = '–'
  return (
    <div className="flex shrink-0 gap-2">
      <span className="w-6 text-right text-sm font-semibold tabular-nums">
        {conCifras ? linea.carreras : vacio}
      </span>
      <span className="w-6 text-right text-sm tabular-nums text-text-secondary">
        {conCifras ? linea.hits : vacio}
      </span>
      <span className="w-6 text-right text-sm tabular-nums text-text-secondary">
        {conCifras ? linea.errores : vacio}
      </span>
    </div>
  )
}

// En escritorio cada equipo ocupa un extremo de la tarjeta: logo grande y nombre debajo.
function EquipoEnfrentado({
  equipo,
  lado,
}: {
  equipo: EquipoPartido
  lado: 'izquierda' | 'derecha'
}) {
  return (
    <div
      className={[
        'flex min-w-0 max-w-full flex-col gap-1',
        lado === 'izquierda' ? 'items-start' : 'items-end',
      ].join(' ')}
    >
      <img src={equipo.logo_url} alt="" className="h-12 w-12 shrink-0" loading="lazy" />
      <span className="max-w-full truncate text-sm font-medium">{equipo.nombre}</span>
    </div>
  )
}

// Marcador de escritorio: carreras del visitante a la izquierda y del local a la derecha.
function MarcadorCarreras({ partido, conCifras }: { partido: PartidoResumen; conCifras: boolean }) {
  if (!conCifras) {
    return <span className="text-3xl text-text-disabled">–</span>
  }
  return (
    <div className="flex items-baseline gap-3 text-4xl font-bold tabular-nums">
      <span>{partido.linea_visitante.carreras}</span>
      <span className="text-2xl font-normal text-text-disabled">–</span>
      <span>{partido.linea_local.carreras}</span>
    </div>
  )
}

function QuienBatea({ enVivo }: { enVivo: EnVivo }) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-0.5 border-t border-border px-3 py-1.5 text-xs text-text-secondary">
      <span>
        <span className="text-text-disabled">Batea: </span>
        {enVivo.bateador || '—'}
      </span>
      <span>
        <span className="text-text-disabled">Lanza: </span>
        {enVivo.lanzador || '—'}
      </span>
    </div>
  )
}

interface ContenidoProps {
  detalle: DetallePartido
  partido: PartidoResumen
}

function ContenidoDetalle({ detalle, partido }: ContenidoProps) {
  return (
    <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <ColumnaEquipo
        titulo={partido.visitante.nombre}
        stats={detalle.stats_visitante}
        pitcher={detalle.pitcher_visitante}
      />
      <ColumnaEquipo
        titulo={partido.local.nombre}
        stats={detalle.stats_local}
        pitcher={detalle.pitcher_local}
      />
    </div>
  )
}

interface ColumnaProps {
  titulo: string
  stats: DetallePartido['stats_local']
  pitcher: StatsPitcher
}

function ColumnaEquipo({ titulo, stats, pitcher }: ColumnaProps) {
  return (
    <section className="flex min-w-0 flex-col gap-3">
      <h3 className="truncate text-sm font-semibold text-mlb-navy">{titulo}</h3>

      <div className="flex flex-col gap-2 rounded-lg bg-surface-secondary p-3">
        <div className="flex flex-wrap items-center gap-3">
          <span className="text-xs uppercase tracking-wide text-text-secondary">Racha</span>
          <BadgeRacha racha={stats.racha} />
          <BadgesUltimos badges={stats.badges} />
        </div>

        <div className="flex gap-6">
          <BloqueMetrica etiqueta="Carreras">
            <Valor>{stats.carreras}</Valor>
          </BloqueMetrica>
          <BloqueMetrica etiqueta="OPS">
            <Valor>{stats.ops}</Valor>
          </BloqueMetrica>
        </div>
      </div>

      <BloquePitcher pitcher={pitcher} />
    </section>
  )
}

function BloqueMetrica({ etiqueta, children }: { etiqueta: string; children: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5">
      <span className="text-xs uppercase tracking-wide text-text-secondary">{etiqueta}</span>
      <span className="text-sm">{children}</span>
    </div>
  )
}

// Los badges de los últimos partidos son círculos con borde, para no confundirse
// con la píldora rellena de la racha actual.
function BadgesUltimos({ badges }: { badges: string[] }) {
  if (badges.length === 0) {
    return <span className="text-text-disabled">—</span>
  }
  return (
    <span className="flex gap-1">
      {badges.map((badge, indice) => (
        <span
          key={indice}
          className={[
            'inline-flex h-5 w-5 items-center justify-center rounded-full border text-[11px] font-semibold',
            badge === 'G' ? 'border-win/50 text-win' : 'border-loss/50 text-loss',
          ].join(' ')}
        >
          {badge}
        </span>
      ))}
    </span>
  )
}

function BloquePitcher({ pitcher }: { pitcher: StatsPitcher }) {
  return (
    <div className="flex flex-col gap-2 rounded-lg bg-surface-secondary p-3">
      <div className="flex min-w-0 items-center gap-3">
        {pitcher.foto ? (
          <img
            src={pitcher.foto}
            alt=""
            className="h-11 w-11 shrink-0 rounded-full object-cover"
            loading="lazy"
          />
        ) : (
          <span className="h-11 w-11 shrink-0 rounded-full bg-border" aria-hidden="true" />
        )}
        <span className="truncate text-sm font-medium">{pitcher.nombre}</span>
      </div>

      <div className="flex flex-col gap-1 border-t border-border pt-2 text-sm">
        <MetricaPitcher
          etiqueta="Récord"
          etiquetaPrimera="Temp"
          valorPrimera={pitcher.record.temp}
          valorVsRival={pitcher.record.vs_r}
        />
        <MetricaPitcher
          etiqueta="ERA"
          etiquetaPrimera="Últ 3"
          valorPrimera={pitcher.era.ult_3}
          valorVsRival={pitcher.era.vs_r}
        />
        <MetricaPitcher
          etiqueta="WHIP"
          etiquetaPrimera="Últ 3"
          valorPrimera={pitcher.whip.ult_3}
          valorVsRival={pitcher.whip.vs_r}
        />
      </div>
    </div>
  )
}

interface MetricaProps {
  etiqueta: string
  etiquetaPrimera: string
  valorPrimera: string
  valorVsRival: string
}

function MetricaPitcher({ etiqueta, etiquetaPrimera, valorPrimera, valorVsRival }: MetricaProps) {
  return (
    <div className="flex flex-wrap items-baseline gap-x-3 gap-y-0.5">
      <span className="w-14 shrink-0 text-text-secondary">{etiqueta}</span>
      <span className="tabular-nums">
        <span className="mr-1 text-xs text-text-disabled">{etiquetaPrimera}</span>
        <Valor>{valorPrimera}</Valor>
      </span>
      <span className="tabular-nums">
        <span className="mr-1 text-xs text-text-disabled">Vs R</span>
        <Valor>{valorVsRival}</Valor>
      </span>
    </div>
  )
}

function Valor({ children }: { children: string }) {
  return (
    <span className={sinDato(children) ? 'text-text-disabled' : 'tabular-nums'}>{children}</span>
  )
}
