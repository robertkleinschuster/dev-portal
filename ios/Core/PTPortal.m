#import "PTPortal.h"
#import "PTJSON.h"

static const NSTimeInterval kTimeout = 30;

@implementation PTAnswer

+ (instancetype)answerWithStatus:(NSInteger)status body:(NSData *)body error:(NSError *)error {
    PTAnswer *a = [self new];
    id json = body.length ? [NSJSONSerialization JSONObjectWithData:body options:0 error:nil] : nil;
    NSString *code = PTStr(PTDict(json)[@"code"]);
    if (!status) a->_outcome = PTOutcomeOffline;
    else if (status == 200 && PTDict(json)) { a->_outcome = PTOutcomeOK; a->_json = json; a->_body = body; }
    else if (status == 403 && [code isEqualToString:@"not_allowed"]) {
        a->_outcome = PTOutcomeRefused;
        a->_message = PTStr(PTDict(json)[@"message"]) ?: @"Dieses Gerät darf das Portal nicht verwenden.";
    } else if (status == 503 && [code isEqualToString:@"not_ready"]) a->_outcome = PTOutcomeNotReady;
    else a->_outcome = PTOutcomeUnexpected;
    return a;
}

// an OK answer whose object isn't what the route promises
- (PTAnswer *)unexpected {
    PTAnswer *a = [PTAnswer new];
    a->_outcome = PTOutcomeUnexpected;
    return a;
}

@end

@implementation PTPortal

- (instancetype)initWithBase:(NSURL *)base {
    if (![base.scheme isEqualToString:@"https"] || !base.host.length || ![base.absoluteString hasSuffix:@"/"]) return nil;
    if ((self = [super init])) {
        _base = base;
        _fetch = ^(NSURLRequest *request, DPFetchDone done) {
            NSURLSessionConfiguration *c = [NSURLSessionConfiguration ephemeralSessionConfiguration];
            c.requestCachePolicy = NSURLRequestReloadIgnoringLocalCacheData;
            c.timeoutIntervalForRequest = kTimeout;
            NSURLSession *session = [NSURLSession sessionWithConfiguration:c];
            [[session dataTaskWithRequest:request completionHandler:^(NSData *data, NSURLResponse *response, NSError *error) {
                NSInteger status = [response isKindOfClass:[NSHTTPURLResponse class]] ? ((NSHTTPURLResponse *)response).statusCode : 0;
                dispatch_async(dispatch_get_main_queue(), ^{ done(status, data, error); });
            }] resume];
            [session finishTasksAndInvalidate];
        };
    }
    return self;
}

- (void)get:(NSString *)path done:(void (^)(PTAnswer *))done {
    NSURL *url = [[NSURL URLWithString:path relativeToURL:_base] absoluteURL];
    NSMutableURLRequest *r = [NSMutableURLRequest requestWithURL:url cachePolicy:NSURLRequestReloadIgnoringLocalCacheData timeoutInterval:kTimeout];
    [r setValue:@"application/json" forHTTPHeaderField:@"Accept"];
    self.fetch(r, ^(NSInteger status, NSData *body, NSError *error) {
        done([PTAnswer answerWithStatus:status body:body error:error]);
    });
}

- (void)loadCatalog:(void (^)(PTAnswer *, PTCatalog *))done {
    [self get:@"api/apps" done:^(PTAnswer *a) {
        PTCatalog *c = a.outcome == PTOutcomeOK ? [PTCatalog catalogWithJSON:a.json] : nil;
        done(a.outcome == PTOutcomeOK && !c ? [a unexpected] : a, c);
    }];
}

- (void)loadProfile:(void (^)(PTAnswer *, PTProfile *))done {
    [self get:@"api/profile" done:^(PTAnswer *a) {
        PTProfile *p = a.outcome == PTOutcomeOK ? [PTProfile profileWithJSON:a.json] : nil;
        done(a.outcome == PTOutcomeOK && !p ? [a unexpected] : a, p);
    }];
}

@end
