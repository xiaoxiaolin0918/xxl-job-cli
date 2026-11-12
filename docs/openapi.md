# XXL-JOB Admin paths used by xxljob

Base URL includes context path, e.g. `http://host:8788/xxl-job-admin`.

Classic Admin UI/form OpenAPI (cookie `XXL_JOB_LOGIN_IDENTITY` after `/login`). Mapped against Admin **2.4.x** controllers (compatible with many 2.3–2.4 / early 3.x UI form surfaces).

## Auth

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/login` | form `userName`, `password` (, `ifRemember` ignored by CLI; local remember uses DPAPI/aes) |
| POST | `/logout` | clear server session |

## Jobs (`/jobinfo`)

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/jobinfo/pageList` | list (start, length, jobGroup, triggerStatus, jobDesc, executorHandler, author) | read |
| POST | `/jobinfo/add` | create (XxlJobInfo form fields) | write |
| POST | `/jobinfo/update` | update | write |
| POST | `/jobinfo/remove` | delete (id) | high |
| POST | `/jobinfo/trigger` | trigger once (id, executorParam, addressList) | high |
| POST | `/jobinfo/start` | start schedule | high |
| POST | `/jobinfo/stop` | stop schedule | high |
| POST | `/jobinfo/nextTriggerTime` | preview next times | read |

## Executors (`/jobgroup`)

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/jobgroup/pageList` | list (start, length, appname, title) | read |
| POST | `/jobgroup/loadById` | get one (id); addressList/registryList | read |
| POST | `/jobgroup/save` | create | write |
| POST | `/jobgroup/update` | update | write |
| POST | `/jobgroup/remove` | delete | high |

## Logs (`/joblog`)

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/joblog/pageList` | list | read |
| POST | `/joblog/logDetailCat` | cat log (logId, fromLineNum) | read |
| POST | `/joblog/logKill` | kill running | high |
| POST | `/joblog/clearLog` | clear history (type 1..9) | high |

## GLUE (`/jobcode`)

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/jobcode/save` | save glueSource + glueRemark | write |

Read path: `glue get` scans `/jobinfo/pageList` (Admin has no JSON loadById for job/GLUE).

## Chart

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/chartInfo` | dashboard chart (startDate, endDate) | read |

HTML dashboard (`GET /`) is not wrapped (no JSON dashboardInfo on classic Admin).

## Registry

| Method | Path | Purpose | Risk |
|--------|------|---------|------|
| POST | `/jobgroup/loadById` / `pageList` | view addresses | read |
| POST | `/api/registryRemove` | JSON body + `XXL-JOB-ACCESS-TOKEN` | high |

Optional request header on all Admin calls: `XXL-JOB-ACCESS-TOKEN` from env `XXLJOB_ACCESS_TOKEN`.

Note: executor remoting `/api/callback|registry` is out of scope except `registryRemove` for ops cleanup.
