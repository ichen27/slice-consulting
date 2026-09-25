import importlib.util
import json
import pathlib
import unittest

class HarnessTests(unittest.TestCase):
    def load(self):
        p=pathlib.Path(__file__).with_name("harness.py")
        self.assertTrue(p.exists(), "benchmark adapter is not implemented")
        s=importlib.util.spec_from_file_location("harness",p); m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m

    def test_longmem_labels_cannot_enter_request(self):
        m=self.load(); row={"question_id":"q", "question":"find ordinary", "answer":"SECRET_GOLD", "question_date":"today", "question_type":"multi-session", "haystack_session_ids":["answer_session_SECRET", "filler"], "haystack_dates":["date1","date2"], "haystack_sessions":[[{"role":"user","content":"ordinary","has_answer":"SECRET_GOLD"}],[{"role":"assistant","content":"other"}]], "answer_session_ids":["answer_session_SECRET"]}
        cases,ex=m.longmem([row]);request=m.request(cases[0],5)
        self.assertNotIn("SECRET",json.dumps(request));self.assertEqual(cases[0]["gold"],["d00000"])
        row["question_id"]="q_abs";self.assertEqual(m.longmem([row])[1],{"abstention":1})

    def test_longmem_duplicate_distractor_ids_keep_distinct_positions(self):
        m=self.load();rows=[{"question_id":"q","question":"q","question_type":"single-session-user","haystack_session_ids":["gold","filler","filler"],"haystack_sessions":[[{"content":"gold text"}],[{"content":"other"}],[{"content":"other"}]],"haystack_dates":["a","b","b"],"answer_session_ids":["gold"]}]
        cases,ex=m.longmem(rows)
        self.assertEqual([x["id"] for x in cases[0]["documents"]],["d00000","d00001","d00002"])
        self.assertEqual(cases[0]["gold"],["d00000"])

    def test_locomo_excludes_non_retrieval_and_unresolved_evidence(self):
        m=self.load(); row={"sample_id":"s","conversation":{"session_1_date_time":"date","session_1":[{"speaker":"A","dia_id":"D1:1","text":"visible"}]}, "qa":[{"question":"q","answer":"secret","evidence":["D1:1"],"category":4},{"question":"q","evidence":["D1:1"],"category":3},{"question":"q","evidence":["D1:1"],"category":5},{"question":"q","evidence":["D99:2"],"category":1}]}
        cases,ex=m.locomo([row]);self.assertEqual(len(cases),1);self.assertEqual(cases[0]["gold"],["d00000"]);self.assertEqual(ex,{"open_domain":1,"adversarial_abstention":1,"unresolved_evidence":1});self.assertNotIn("secret",json.dumps(m.request(cases[0],5)))

    def test_convo_removes_evidence_flags_and_revealing_ids(self):
        m=self.load(); msgs=[{"speaker":"User","text":"ordinary"}];row={"contextSize":50,"evidenceItems":[{"question":"what","answer":"SECRET","conversations":[{"messages":msgs}]}],"conversations":[{"id":"evidence_SECRET","containsEvidence":True,"messages":msgs,"model_name":"SECRET"},{"id":"filler","containsEvidence":False,"messages":[{"speaker":"User","text":"other"}]}]}
        cases,ex=m.convomem([row]);self.assertEqual(len(cases),1);self.assertNotIn("SECRET",json.dumps(m.request(cases[0],5)));self.assertEqual(cases[0]["gold"],["d00000"])

    def test_convo_case_flags_do_not_count_other_questions_evidence(self):
        m=self.load()
        convos=[{"id":"c1","containsEvidence":True,"messages":[{"speaker":"User","text":"first"}]}, {"id":"c2","containsEvidence":True,"messages":[{"speaker":"User","text":"second"}]}]
        items=[{"question":"first?","conversations":[convos[0]]}, {"question":"second?","conversations":[convos[1]]}]
        cases,ex=m.convomem([{"contextSize":50,"conversations":convos,"evidenceItems":items}])
        chosen=m.convo_selection(0,2)
        self.assertEqual(cases[0]["gold"],[f"d{chosen:05d}"])
        self.assertEqual(m.score([f"d{1-chosen:05d}"],cases[0]["gold"])["recall_any"],0)

    def test_dataset_tampering_is_rejected_before_loading(self):
        import tempfile
        m=self.load()
        with tempfile.TemporaryDirectory() as tmp:
            p=pathlib.Path(tmp);(p/"data.json").write_text("[]")
            with self.assertRaisesRegex(ValueError,"hash mismatch"):
                m.load_data(p,{"filename":"data.json","sha256":"0"*64})

    def test_any_and_all_distinct_and_predictions_validated(self):
        m=self.load();self.assertEqual(m.score(["a","c"],["a","b"]),{"recall_any":1,"recall_all":0,"evidence_recall":0.5})
        with self.assertRaises(ValueError):m.validate_prediction({"id":"q","documents":[{"id":"a"}],"k":5},{"id":"wrong","ranked_ids":["a"]})
        with self.assertRaises(ValueError):m.validate_prediction({"id":"q","documents":[{"id":"a"}],"k":5},{"id":"q","ranked_ids":["a","a"]})

if __name__=="__main__": unittest.main()
