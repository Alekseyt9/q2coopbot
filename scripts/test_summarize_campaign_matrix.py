import unittest

from summarize_campaign_matrix import aggregate, summarize


class PrefixTests(unittest.TestCase):
    def setUp(self):
        self.profile = {'route': ['base1','base2','base3','base2','boss2']}
        self.result = dict(port=1, seed=103, arm='u1', start_visit=0, entry='base1', exit_code=0,stop_reason='victory')
        self.report = dict(deaths=0, unknown_deaths=0, server_intervals=120, damage_telemetry_valid=True,
                           boss2_victory_screen=True, verified_visits=5, visits=[
                               dict(map=level, route_index=i, route_index_verified=True, first_frame=1, last_frame=25, frame_gaps=0)
                               for i,level in enumerate(self.profile['route'])])

    def status(self,exact=True):
        return summarize(self.result,self.report,self.profile,exact)

    def test_return_requires_a_distinct_index(self):
        self.assertTrue(self.status()['full_campaign'])
        self.report['visits'][3]['route_index']=1
        self.assertFalse(self.status()['full_campaign'])
        self.assertEqual(self.status()['transitions'],2)

    def test_early_return_breaks_the_entire_prefix(self):
        self.report['visits'][1]['checked_objective']='return_key'
        self.assertEqual(self.status()['transitions'],1)
        self.assertFalse(self.status()['full_campaign'])
        self.report['visits'][1]['objective_confirmed']=True
        self.assertTrue(self.status()['full_campaign'])

    def test_independent_finish_is_not_a_full_game(self):
        self.result.update(start_visit=3,entry='base2')
        self.report['visits']=self.report['visits'][3:]
        for i,v in enumerate(self.report['visits']):
            v['route_index']=i
        self.report['verified_visits']=2
        status=self.status()
        self.assertFalse(status['full_campaign'])
        board=aggregate([status],self.profile,'u1')
        self.assertEqual(board['best_prefix'],0)
        self.assertEqual(board['rows'][3]['other_start'],1)
        self.assertEqual(board['rows'][1]['other_start'],0)
        self.assertEqual(board['rows'][4]['from_base1'],0)

    def test_require_exact_route_telemetry_and_victory(self):
        self.assertFalse(self.status(False)['full_campaign'])
        self.report['boss2_victory_screen']=False
        self.assertFalse(self.status()['full_campaign'])
        self.report.update(boss2_victory_screen=True,damage_telemetry_valid=False)
        self.assertFalse(self.status()['qualified'])
        self.report['damage_telemetry_valid']=True
        self.result['stop_reason']='external_stop'
        self.assertFalse(self.status()['qualified'])


if __name__ == '__main__':
    unittest.main()
