package events

import "time"

// nowUTC retorna el instante actual en UTC.
//
// Se mantiene local para que el paquete events no dependa de platform/clock
// (evita una dependencia innecesaria entre paquetes transversaless).
func nowUTC() time.Time { return time.Now().UTC() }
