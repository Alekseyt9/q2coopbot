"""Aggregate completed loopback campaign trials without joining independent starts."""
import argparse
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
FINISHED = {'frame_budget', 'stall_60s', 'wall_budget', 'transition_limit', 'victory'}


def read(path):
    return json.loads(path.read_text(encoding="utf-8-sig"))


def sha(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def write(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=path.parent, mode="w", encoding="utf-8", delete=False) as f:
        f.write(data)
    Path(f.name).replace(path)


def verify_setup(folder, result, profile):
    """Check stock launch, original entry, declared route, command source and recorded binary hashes."""
    i = result['start_visit']
    route = profile['route']
    if not 0 <= i < len(route) or result['independent_segment'] != (i != 0):
        raise ValueError("invalid start index")
    spot = profile['start_spots'][i]
    entry = route[i] + ('$' + spot if spot else '')
    if result['entry'] != entry:
        raise ValueError('other start spot or profile')
    if result.get("exit_code") != 0:
        raise ValueError('failed client')
    cfg = read(folder / 'config.json')
    if sha(folder / 'config.json') != result['config_sha256'].lower():
        raise ValueError("configuration hash mismatch")
    if cfg['server']['host'] != "127.0.0.1" or cfg['server']['port'] != result['port']:
        raise ValueError('server identity mismatch')
    if cfg.get('test') != {'campaign_combat_evaluation': True} or cfg['run']['mode'] != 'campaign':
        raise ValueError('nonstandard test settings')
    args = result['server_args'].split()
    if not args or args[0] != '-portable' or args[-2:] != ['+exec', 'entry.cfg']:
        raise ValueError('unrecognized server arguments')
    body = args[1:-2]
    opts = dict(zip(body[1::3], body[2::3]))
    if (len(body) != len(opts)*3 or any(k != '+set' for k in body[::3]) or
            opts.get('coop') != '1' or opts.get('cheats') != '0' or opts.get('deathmatch') != '0' or
            opts.get('skill') != '1' or opts.get('timescale') != '2' or
            opts.get('g_test_seed') != str(result['seed'])):
        raise ValueError("nonstandard server settings")
    if (folder / 'runtime/baseq2/entry.cfg').read_text(encoding='utf-8-sig').strip() != f'map "{entry}"':
        raise ValueError('modified entry')
    matrix = folder.parent
    pins = read(matrix/'manifest.json')['sha256']
    declared = read(matrix/'profile.json')
    if sha(matrix/'profile.json') != pins['profile'].lower():
        raise ValueError("profile hash mismatch")
    suffix = declared['route'][i:]
    if (cfg['run'].get('campaign_route') or []) != (suffix if len(suffix) > 1 else []):
        raise ValueError('route and trial configuration differ')
    if sha(matrix/'q2coopbot.exe') != pins['client'].lower():
        raise ValueError('client hash mismatch')
    network = ''
    mode = result['arm']
    if mode != 'rules':
        name = 'candidate' if mode == 'candidate' else 'weights'
        model = matrix / (name+'.json')
        if cfg['combat']['mode'] != 'learned' or Path(cfg['combat']['provider_file']).resolve() != model.resolve():
            raise ValueError("wrong provider file")
        network = sha(model)
        if network != pins[name].lower() or network != result.get('weights_sha256',network).lower():
            raise ValueError('provider hash mismatch')
    elif cfg['combat']['mode'] != 'rules':
        raise ValueError('wrong rules mode')
    return pins['client'].lower(),network,suffix == route[i:]


def summarize(result, report, profile, exact):
    """Keep the longest verified *prefix* of this one run. Never skip a failed gate."""
    start = result['start_visit']
    out = dict(port=result['port'], seed=result['seed'], arm=result['arm'], start=start, entry=result['entry'],
               stop=result['stop_reason'], deaths=report['deaths'], unknown_deaths=report['unknown_deaths'],
               intervals=report['server_intervals'], exact_route=exact, visits=[], warnings=report.get('objective_warnings',[]))
    route = profile['route']
    ok = result.get('exit_code') == 0 and result['stop_reason'] in FINISHED and report['damage_telemetry_valid']
    out['normal_finish'] = ok
    out['mismatch'] = report.get('route_mismatch','')
    for local, v in enumerate(report['visits'][:report['verified_visits']]):
        if (start+local >= len(route) or route[start+local] != v['map'] or not v['route_index_verified']
                or v['route_index'] != local):
            break
        out['visits'].append(dict(map=v['map'], index=start+local, deaths=len(v.get('deaths') or []),
                                  frame_gaps=v['frame_gaps'], frames=v['last_frame']-v['first_frame'],
                                  telefrags=v.get('telefrags',0), max_cubes=v.get('max_power_cubes',0),
                                  state=v.get('last_state',''), objective=v.get('checked_objective',''),
                                  missing=bool(v.get('checked_objective')) and not v.get('objective_confirmed',False)))
    prefix = 0
    for v in out['visits'][:-1]:
        if v['missing']:
            break
        prefix += 1
    out['transitions'] = prefix
    out['qualified'] = ok and bool(out['visits']) and not out['mismatch']
    out['victory'] = bool(report.get('boss2_victory_screen'))
    out['full_campaign'] = (start == 0 and exact and out['qualified'] and out['victory']
                            and not out['warnings'] and len(out['visits']) == len(route) and prefix == len(route)-1)
    return out


def evaluate(file, tool, version, base, profile):
    folder = file.parent
    try:
        result = read(file)
        client, weights, exact = verify_setup(folder,result,profile)
        # Re-evaluate old trials with current objective checks, without rewriting the original reports.
        key = hashlib.sha256(version.encode())
        for part in ('config.json','server.log','bot.jsonl.gz','bot.err'):
            key.update(sha(folder/part).encode())
        cache = base/'replay'/f'{key.hexdigest()}.json'
        if not cache.is_file():
            run = subprocess.run([tool, '-dir', folder], capture_output=True, check=True)
            data = json.loads(run.stdout)
            write(cache, json.dumps(data,ensure_ascii=False,separators=(',',':')))
        else:
            data = read(cache)
        status = summarize(result,data,profile,exact)
        status.update(client=client,weights=weights,folder=str(folder))
        return status
    except (ValueError, KeyError, TypeError, OSError, subprocess.SubprocessError) as err:
        return dict(folder=str(folder), error=str(err) if not isinstance(err,subprocess.CalledProcessError)
                    else err.stderr.decode(errors='replace')[:240])


def aggregate(trials, profile, arm):
    route = profile['route']
    good = [r for r in trials if 'error' not in r and r['arm']==arm and r['qualified']]
    from_start = [r for r in good if r['start']==0]
    best = max(from_start, key=lambda x:(x['transitions'],-x['deaths']),default=None)
    rows=[]
    for i,level in enumerate(route):
        def entered(r):
            return r['start'] <= i <= r['start'] + r['transitions']
        seen = [r for r in good if entered(r)]
        crossed = [r for r in seen if (r['start'] + r['transitions']>i if i+1<len(route) else r['victory'])]
        standalone = [r for r in crossed if r['start']>0]
        all_deaths = [r['visits'][i-r['start']]['deaths'] for r in crossed]
        rows.append(dict(index=i, level=level, following=route[i+1] if i+1<len(route) else 'end.cin',
                         seen=len(seen), from_base1=len(crossed)-len(standalone), other_start=len(standalone),
                         min_deaths=min(all_deaths,default=None), ports=[r['port'] for r in crossed]))
    return dict(arm=arm,qualified=len(good),from_start=len(from_start),wins=sum(r['full_campaign'] for r in good),
                best_port=best['port'] if best else None,best_prefix=best['transitions'] if best else 0,rows=rows)



def markdown(data):
    skipped=Counter(r['error'] for r in data['trials'] if 'error' in r)
    lines=['# Проверка цепочек кампании','',
           f"Завершённых записей {len(data['trials'])}. Отсеяно на проверке входных данных {sum(skipped.values())}.",
           'Учитываются штатно завершённые локальные прогоны без подмены инвентаря, с подтверждёнными индексами, телеметрией и проверками целей, которые поддерживает текущий анализатор.',
           'Каждая цепочка обрывается при первом неподтверждённом задании. Данные разных запусков не соединяются.',
           'Таблица объединяет разные сборки и бюджеты. Числа описывают покрытие, сравнивать качество моделей по этим суммам нельзя.',
           '']
    for group in data['coverage']:
        if not group['qualified']:
            continue
        rows=group['rows']
        covered=sum(bool(x['ports']) for x in rows[:-1])
        lines.extend([f"## {group['arm']}",'',
                      f"Прогонов {group['qualified']}, из них с начала игры {group['from_start']}. Полных прохождений {group['wins']}.",
                      f"Участков с подтверждённым переходом {covered} из {len(rows)-1}. Кинематографическая концовка учитывается отдельно.",
                      ''])
        if group['best_port'] is not None:
            chain=' → '.join(x['level'] for x in rows[:group['best_prefix']+1])
            lines.extend([f"Самая длинная непрерывная цепочка с начала игры в запуске {group['best_port']}",'',chain,''])
        lines.extend(['| Визит | Переход | Входов | Прошли от base1 | Прошли с другого старта | Мин. смертей на карте при успехе | Пример |',
                      '|---:|---|---:|---:|---:|---:|---:|'])
        for r in rows:
            deaths=r['min_deaths'] if r['min_deaths'] is not None else '—'
            ref=r['ports'][-1] if r['ports'] else '—'
            lines.append(f"| {r['index']} | {r['level']} → {r['following']} | {r['seen']} | {r['from_base1']} | {r['other_start']} | {deaths} | {ref} |")
        lines.append('')
    return '\n'.join(lines)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,default=ROOT/'workspace/artifacts')
    parser.add_argument('--profile',type=Path,default=ROOT/'scripts/campaign_profile.json')
    parser.add_argument('--reporter',type=Path,required=True,help='compiled cmd/q2campaign-report')
    parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--workers',type=int,choices=range(1,9),default=2)
    args=parser.parse_args()
    tool=args.reporter.resolve()
    version=sha(tool)
    profile=read(args.profile)
    paths=sorted(args.root.resolve().glob('u1-matrix-*/chain-*/result.json'))
    def check(file):
        return evaluate(file,tool,version,args.output,profile)
    records=[]
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        for index,row in enumerate(pool.map(check,paths),1):
            records.append(row)
            if index%20==0 or index==len(paths):
                print(f"{index}/{len(paths)} rejected {sum('error' in t for t in records)}", flush=True)
    arms=sorted({r['arm'] for r in records if 'error' not in r},key=lambda x:(x!='u1',x))
    data=dict(reporter=version,profile=sha(args.profile),trials=records,coverage=[aggregate(records,profile,arm) for arm in arms])
    write(args.output/'board.json',json.dumps(data,ensure_ascii=False,indent=2))
    write(args.output/'board.md',markdown(data))
    if not arms:
        raise SystemExit('No verified input records. Inspect board.json.')


if __name__=='__main__':
    main()
