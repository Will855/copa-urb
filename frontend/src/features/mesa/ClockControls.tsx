import { useState } from 'react';
import { Pause, Play, Timer, Trophy, Zap } from 'lucide-react';
import { useMesaStore } from '@/features/mesa/store';
import { useLocalSnapshot } from '@/features/mesa/useMesaView';
import { Button } from '@/shared/ui/Button';
import { Modal } from '@/shared/ui/Modal';

/**
 * Controles del Operador 1 (Reloj).
 *
 * Solo puede tocar el reloj, el periodo, los timeouts y el cierre. La
 * segregacion la impone el servidor; esta vista solo refleja lo que el
 * rol puede hacer.
 */
export function ClockControls({ disabled }: { disabled?: boolean }) {
  const snapshot = useLocalSnapshot();
  const sendClock = useMesaStore((s) => s.sendClock);
  const rules = useMesaStore((s) => s.rules);

  const [confirmPeriod, setConfirmPeriod] = useState(false);
  const [confirmFinish, setConfirmFinish] = useState(false);
  const [mvpId, setMvpId] = useState<string>('');

  const running = snapshot.clock.isRunning;
  const finished = snapshot.status === 'FINISHED';

  return (
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-2">
        <Button
          size="xl"
          variant={running ? 'warning' : 'primary'}
          disabled={disabled || finished}
          onClick={() => void sendClock(running ? 'PAUSE' : 'START')}
          icon={running ? <Pause className="h-6 w-6" /> : <Play className="h-6 w-6" />}
        >
          {running ? 'PAUSAR' : 'INICIAR'}
        </Button>

        <Button
          size="xl"
          variant="secondary"
          disabled={disabled || finished}
          onClick={() => setConfirmPeriod(true)}
          icon={<Timer className="h-6 w-6" />}
        >
          CAMBIAR PERIODO
        </Button>
      </div>

      <div className="grid grid-cols-2 gap-2">
        <Button
          size="xl"
          variant="secondary"
          disabled={disabled || finished}
          onClick={() => void sendClock('TIMEOUT', { teamId: snapshot.homeTeamId })}
          icon={<Zap className="h-5 w-5" />}
        >
          TIMEOUT LOCAL
        </Button>
        <Button
          size="xl"
          variant="secondary"
          disabled={disabled || finished}
          onClick={() => void sendClock('TIMEOUT', { teamId: snapshot.awayTeamId })}
          icon={<Zap className="h-5 w-5" />}
        >
          TIMEOUT VISITANTE
        </Button>
      </div>

      <Button
        size="xl"
        variant="danger"
        block
        disabled={disabled || finished}
        onClick={() => setConfirmFinish(true)}
        icon={<Trophy className="h-6 w-6" />}
      >
        FINALIZAR PARTIDO
      </Button>

      <Modal
        open={confirmPeriod}
        title="Cambiar de periodo"
        description={
          <>
            Se cerrara el {snapshot.clock.period === 1 ? 'primer' : 'segundo'} tiempo y el reloj
            quedara en cero para el periodo {snapshot.clock.period === 1 ? 2 : 3}.
            <br />
            <span className="text-amber-300">Esta accion no se puede deshacer.</span>
          </>
        }
        confirmLabel="Cambiar periodo"
        confirmVariant="warning"
        onClose={() => setConfirmPeriod(false)}
        onConfirm={() => {
          setConfirmPeriod(false);
          void sendClock('SWITCH_PERIOD');
        }}
      />

      <Modal
        open={confirmFinish}
        title="Finalizar partido"
        description="Elige el MVP del partido y confirma. El partido queda cerrado y ya no admite eventos."
        confirmLabel="Finalizar"
        confirmVariant="danger"
        onClose={() => setConfirmFinish(false)}
        onConfirm={() => {
          setConfirmFinish(false);
          void sendClock('FINISH', { mvpPlayerId: mvpId || undefined });
        }}
      >
        <MvpSelect value={mvpId} onChange={setMvpId} />
        <p className="mt-2 text-[11px] text-slate-500">
          Reglas activas: {rules.halfDurationMinutes} min por tiempo, {rules.timeoutsPerHalf}{' '}
          timeout por equipo.
        </p>
      </Modal>
    </div>
  );
}

/** Selector de MVP: lista de jugadores de ambos equipos. */
export function MvpSelect({
  value,
  onChange,
}: {
  value: string;
  onChange: (v: string) => void;
}) {
  const players = useMesaStore((s) => s.players);

  if (players.length === 0) {
    return (
      <p className="rounded-lg border border-pitch-700 bg-pitch-900 px-3 py-2 text-xs text-slate-400">
        Sin plantilla cargada: se puede finalizar sin MVP.
      </p>
    );
  }

  return (
    <div className="max-h-56 overflow-y-auto rounded-lg border border-pitch-700 bg-pitch-900 p-2">
      <button
        type="button"
        onClick={() => onChange('')}
        className={`mb-1 w-full rounded px-2 py-1.5 text-left text-xs ${
          value === '' ? 'bg-emerald-500/20 text-emerald-200' : 'text-slate-400'
        }`}
      >
        Sin MVP
      </button>
      {players.map((p) => (
        <button
          key={p.playerId}
          type="button"
          onClick={() => onChange(p.playerId)}
          className={`flex w-full items-center gap-2 rounded px-2 py-1.5 text-left text-xs ${
            value === p.playerId ? 'bg-emerald-500/20 text-emerald-200' : 'text-slate-300'
          }`}
        >
          <span className="tabular w-6 shrink-0 text-slate-500">{p.jerseyNumber}</span>
          <span className="min-w-0 flex-1 truncate">{p.fullName}</span>
          {p.isGoalkeeper ? <span className="text-[10px] text-slate-500">POR</span> : null}
        </button>
      ))}
    </div>
  );
}
