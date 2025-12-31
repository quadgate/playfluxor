Runtime
(ROOT ENT)
INIT
RUNNNING
DRAINING
STOPPED
Context Tree
ENT = State + Context + Events
Context = Excution Permission, not state
Job LifeCycle
REGISTERED -> SCHEDULED -> RUNNING -> DONE | FAILED | SKIPPED
Job Context
Runtime ctx
  Scheduler ctx
    Job ctx (Timeout / no-verlap)

Html Interepter
